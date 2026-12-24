package clients

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfsdk "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/upjet/v2/pkg/terraform"

	clusterv1beta1 "github.com/STASiAN/crossplane-provider-selectel/apis/cluster/v1beta1"
	namespacedv1beta1 "github.com/STASiAN/crossplane-provider-selectel/apis/namespaced/v1beta1"
	"github.com/STASiAN/crossplane-provider-selectel/internal/tfprovider"
)

const (
	// error messages
	errNoProviderConfig     = "no providerConfigRef provided"
	errGetProviderConfig    = "cannot get referenced ProviderConfig"
	errTrackUsage           = "cannot track ProviderConfig usage"
	errExtractCredentials   = "cannot extract credentials"
	errUnmarshalCredentials = "cannot unmarshal selectel credentials as JSON"
	errConfigureProvider    = "cannot configure the Selectel Terraform provider"
	errMissingCredentials   = "selectel credentials miss the required keys: %s"
	errCredentialType       = "selectel credentials key %q must be a string, got %T"

	// Selectel Terraform provider configuration attribute names.
	keyAuthURL        = "auth_url"
	keyAuthRegion     = "auth_region"
	keyDomainName     = "domain_name"
	keyUsername       = "username"
	keyPassword       = "password"
	keyUserDomainName = "user_domain_name"
	keyProjectID      = "project_id"
	keyRegion         = "region"
)

var (
	// requiredKeys are the attributes the Terraform provider requires.
	requiredKeys = []string{keyAuthURL, keyAuthRegion, keyDomainName, keyUsername, keyPassword}
	// optionalKeys are only used by the provider as import defaults, except
	// user_domain_name.
	optionalKeys = []string{keyUserDomainName, keyProjectID, keyRegion}
)

// TerraformSetupBuilder builds Terraform a terraform.SetupFn function which
// returns Terraform provider setup configuration
func TerraformSetupBuilder(version, providerSource, providerVersion string) terraform.SetupFn {
	providers := newProviderCache(providerVersion, providerTTL)

	return func(ctx context.Context, client client.Client, mg resource.Managed) (terraform.Setup, error) {
		ps := terraform.Setup{
			Version: version,
			Requirement: terraform.ProviderRequirement{
				Source:  providerSource,
				Version: providerVersion,
			},
		}

		pcSpec, err := resolveProviderConfig(ctx, client, mg)
		if err != nil {
			return terraform.Setup{}, errors.Wrap(err, "cannot resolve provider config")
		}

		data, err := resource.CommonCredentialExtractor(ctx, pcSpec.Credentials.Source, client, pcSpec.Credentials.CommonCredentialSelectors)
		if err != nil {
			return ps, errors.Wrap(err, errExtractCredentials)
		}
		creds := map[string]any{}
		if err := json.Unmarshal(data, &creds); err != nil {
			return ps, errors.Wrap(err, errUnmarshalCredentials)
		}

		ps.Configuration, err = providerConfiguration(creds)
		if err != nil {
			return ps, err
		}

		// The upstream provider is an SDKv2 provider muxed with a Plugin
		// Framework one that reuses the SDKv2 provider's configured client.
		// The SDKv2 resources take that client as the provider meta; the
		// Framework resources take it from the Framework provider, which
		// upjet configures with ps.Configuration.
		sdk, err := providers.get(ctx, ps.Configuration)
		if err != nil {
			return ps, errors.Wrap(err, errConfigureProvider)
		}
		ps.Meta = sdk.Meta()
		ps.FrameworkProvider = tfprovider.Framework(sdk)
		return ps, nil
	}
}

// providerConfiguration maps the credentials to the Selectel Terraform
// provider configuration. `auth_url`, `auth_region`, `domain_name`, `username`
// and `password` are required; `user_domain_name`, `project_id` and `region`
// are optional. Every attribute of the provider is a string, while values
// like the account ID in `domain_name` are numbers that are easily written
// unquoted in the credentials JSON, so numbers and booleans are converted to
// strings.
func providerConfiguration(creds map[string]any) (map[string]any, error) {
	cfg := map[string]any{}
	for _, k := range append(append([]string{}, requiredKeys...), optionalKeys...) {
		v, ok := creds[k]
		if !ok || v == nil {
			continue
		}
		s, err := stringValue(k, v)
		if err != nil {
			return nil, err
		}
		if s != "" {
			cfg[k] = s
		}
	}
	var missing []string
	for _, k := range requiredKeys {
		if _, ok := cfg[k]; !ok {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		return nil, errors.Errorf(errMissingCredentials, strings.Join(missing, ", "))
	}
	return cfg, nil
}

// stringValue returns the string form of a scalar credentials value.
func stringValue(key string, v any) (string, error) {
	switch t := v.(type) {
	case string:
		// The password is taken verbatim.
		if key == keyPassword {
			return t, nil
		}
		return strings.TrimSpace(t), nil
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64), nil
	case bool:
		return strconv.FormatBool(t), nil
	default:
		return "", errors.Errorf(errCredentialType, key, v)
	}
}

// providerTTL bounds how long one configured SDKv2 provider is reused.
//
// The provider's meta, a *selectel.Config, caches a selvpc client per project
// for its whole life, and most resources build their service clients from
// that client's last Keystone token (selvpcclient.GetXAuthToken). That token
// is never renewed: a token lives about 24h, after which every such request
// fails with 401. A Terraform run is short enough not to notice; a provider
// pod is not. Replacing the provider well within the token lifetime makes the
// next use authenticate again. The margin covers the longest asynchronous
// operations (a database or a Managed Kubernetes cluster takes up to an hour),
// which keep the provider they started with.
const providerTTL = 6 * time.Hour

// providerCache keeps one configured SDKv2 provider per provider
// configuration for at most ttl, so that a reconciliation does not issue a
// Keystone token each time, while tokens are still renewed (see providerTTL).
// Expired entries, including those of rotated credentials, are dropped.
type providerCache struct {
	version string
	ttl     time.Duration
	now     func() time.Time

	mu        sync.Mutex
	providers map[[sha256.Size]byte]cachedProvider
}

type cachedProvider struct {
	provider   *sdkschema.Provider
	configured time.Time
}

func newProviderCache(version string, ttl time.Duration) *providerCache {
	return &providerCache{
		version:   version,
		ttl:       ttl,
		now:       time.Now,
		providers: map[[sha256.Size]byte]cachedProvider{},
	}
}

func (c *providerCache) get(ctx context.Context, cfg map[string]any) (*sdkschema.Provider, error) {
	key, err := configurationKey(cfg)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	for k, e := range c.providers {
		if now.Sub(e.configured) >= c.ttl {
			delete(c.providers, k)
		}
	}
	if e, ok := c.providers[key]; ok {
		return e.provider, nil
	}
	p, err := configureSDKProvider(ctx, c.version, cfg)
	if err != nil {
		return nil, err
	}
	c.providers[key] = cachedProvider{provider: p, configured: now}
	return p, nil
}

// configureSDKProvider returns a new SDKv2 provider configured with cfg.
// Configuring does not call the API: the provider authenticates on first use.
func configureSDKProvider(ctx context.Context, version string, cfg map[string]any) (*sdkschema.Provider, error) {
	p := tfprovider.SDK(version)
	if diags := p.Configure(ctx, tfsdk.NewResourceConfigRaw(cfg)); diags.HasError() {
		msgs := make([]string, 0, len(diags))
		for _, d := range diags {
			msgs = append(msgs, strings.TrimSpace(d.Summary+" "+d.Detail))
		}
		return nil, errors.New(strings.Join(msgs, "; "))
	}
	return p, nil
}

// configurationKey is a digest of the provider configuration.
func configurationKey(cfg map[string]any) ([sha256.Size]byte, error) {
	// The keys of a marshaled map are sorted.
	b, err := json.Marshal(cfg)
	if err != nil {
		return [sha256.Size]byte{}, err
	}
	return sha256.Sum256(b), nil
}

func toSharedPCSpec(pc *clusterv1beta1.ProviderConfig) (*namespacedv1beta1.ProviderConfigSpec, error) {
	if pc == nil {
		return nil, nil
	}
	data, err := json.Marshal(pc.Spec)
	if err != nil {
		return nil, err
	}

	var mSpec namespacedv1beta1.ProviderConfigSpec
	err = json.Unmarshal(data, &mSpec)
	return &mSpec, err
}

func resolveProviderConfig(ctx context.Context, crClient client.Client, mg resource.Managed) (*namespacedv1beta1.ProviderConfigSpec, error) {
	switch managed := mg.(type) {
	case resource.LegacyManaged: //nolint:staticcheck // still handling cluster-scoped behavior
		return resolveLegacy(ctx, crClient, managed)
	case resource.ModernManaged:
		return resolveModern(ctx, crClient, managed)
	default:
		return nil, errors.New("resource is not a managed resource")
	}
}

func resolveLegacy(ctx context.Context, client client.Client, mg resource.LegacyManaged) (*namespacedv1beta1.ProviderConfigSpec, error) { //nolint:staticcheck // still handling cluster-scoped behavior
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, errors.New(errNoProviderConfig)
	}
	pc := &clusterv1beta1.ProviderConfig{}
	if err := client.Get(ctx, types.NamespacedName{Name: configRef.Name}, pc); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	t := resource.NewLegacyProviderConfigUsageTracker(client, &clusterv1beta1.ProviderConfigUsage{})
	if err := t.Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}

	return toSharedPCSpec(pc)
}

func resolveModern(ctx context.Context, crClient client.Client, mg resource.ModernManaged) (*namespacedv1beta1.ProviderConfigSpec, error) {
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, errors.New(errNoProviderConfig)
	}

	pcRuntimeObj, err := crClient.Scheme().New(namespacedv1beta1.SchemeGroupVersion.WithKind(configRef.Kind))
	if err != nil {
		return nil, errors.Wrap(err, "unknown GVK for ProviderConfig")
	}
	pcObj, ok := pcRuntimeObj.(client.Object)
	if !ok {
		// This indicates a programming error, types are not properly generated
		return nil, errors.New(" is not an Object")
	}

	// Namespace will be ignored if the PC is a cluster-scoped type
	if err := crClient.Get(ctx, types.NamespacedName{Name: configRef.Name, Namespace: mg.GetNamespace()}, pcObj); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	var pcSpec namespacedv1beta1.ProviderConfigSpec
	pcu := &namespacedv1beta1.ProviderConfigUsage{}
	switch pc := pcObj.(type) {
	case *namespacedv1beta1.ProviderConfig:
		pcSpec = pc.Spec
		if err := checkNamespacedSource(pcSpec.Credentials.Source); err != nil {
			return nil, err
		}
		if pcSpec.Credentials.SecretRef != nil {
			pcSpec.Credentials.SecretRef.Namespace = mg.GetNamespace()
		}
	case *namespacedv1beta1.ClusterProviderConfig:
		pcSpec = pc.Spec
	default:
		return nil, errors.New("unknown provider config type")
	}
	t := resource.NewProviderConfigUsageTracker(crClient, pcu)
	if err := t.Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}
	return &pcSpec, nil
}
