package config

import (
	// Note(turkenh): we are importing this to embed provider schema document
	_ "embed"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/STASiAN/crossplane-provider-selectel/internal/tfprovider"
)

const (
	resourcePrefix = "selectel"
	modulePath     = "github.com/STASiAN/crossplane-provider-selectel"
)

// tfProviderVersion is only reported to the embedded Terraform provider.
const tfProviderVersion = "crossplane"

//go:embed schema.json
var providerSchema string

//go:embed provider-metadata.yaml
var providerMetadata string

// GetProvider returns provider configuration
func GetProvider() *ujconfig.Provider {
	return newProvider("selectel.crossplane.io")
}

// GetProviderNamespaced returns the namespaced provider configuration
func GetProviderNamespaced() *ujconfig.Provider {
	return newProvider("selectel.m.crossplane.io",
		ujconfig.WithExampleManifestConfiguration(ujconfig.ExampleManifestConfiguration{
			ManagedResourceNamespace: "crossplane-system",
		}))
}

func newProvider(rootGroup string, opts ...ujconfig.ProviderOption) *ujconfig.Provider {
	// The upstream provider muxes an SDKv2 provider with a Plugin Framework
	// one; upjet reconciles the resources of each through the matching client.
	sdk := tfprovider.SDK(tfProviderVersion)
	fw := tfprovider.Framework(sdk)
	sdkResources, fwResources := splitResources(sdk, fw)

	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata),
		append([]ujconfig.ProviderOption{
			ujconfig.WithRootGroup(rootGroup),
			// No resource goes through the Terraform CLI.
			ujconfig.WithIncludeList([]string{}),
			ujconfig.WithTerraformProvider(sdk),
			ujconfig.WithTerraformPluginSDKIncludeList(sdkResources),
			ujconfig.WithTerraformPluginFrameworkProvider(fw),
			ujconfig.WithTerraformPluginFrameworkIncludeList(fwResources),
			ujconfig.WithFeaturesPackage("internal/features"),
			ujconfig.WithDefaultResourceOptions(
				ExternalNameConfigurations(),
				GroupKindOverrides(),
				References(),
				NoLateInitOfExclusiveArguments(),
				NotFoundOnRead(),
				NoLocalFiles(),
				GuardCreateResult(),
			),
		}, opts...)...)

	// The value of a Prometheus metric token is a credential, but upstream
	// does not mark it sensitive, so it would be published in
	// status.atProvider. As a sensitive attribute it goes to the connection
	// secret instead.
	pc.AddResourceConfigurator("selectel_dbaas_prometheus_metric_token_v1", func(r *ujconfig.Resource) {
		r.TerraformResource.Schema["value"].Sensitive = true
	})

	pc.ConfigureResources()
	return pc
}

// splitResources returns the include lists of the configured resources (see
// ExternalNameConfigs) served by the SDKv2 provider and by the Plugin
// Framework provider.
func splitResources(sdk *sdkschema.Provider, fw provider.Provider) (sdkResources, fwResources []string) {
	framework := tfprovider.ResourceNames(fw)
	for name := range ExternalNameConfigs {
		// $ is added to match the exact string since the format is regex.
		switch {
		case framework[name]:
			fwResources = append(fwResources, name+"$")
		case sdk.ResourcesMap[name] != nil:
			sdkResources = append(sdkResources, name+"$")
		default:
			panic("resource " + name + " is not served by the embedded Terraform provider")
		}
	}
	return sdkResources, fwResources
}
