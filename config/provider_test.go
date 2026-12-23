package config

import (
	"context"
	"slices"
	"sort"
	"strings"
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"

	"github.com/STASiAN/crossplane-provider-selectel/internal/tfprovider"
)

// frameworkResources are the resources served by the Plugin Framework half of
// the upstream provider; everything else is an SDKv2 resource.
var frameworkResources = []string{
	"selectel_compute_image_access_accept_v2",
	"selectel_compute_image_access_v2",
	"selectel_compute_image_v2",
	"selectel_compute_volume_v3",
	"selectel_filestorage_share_access_v2",
	"selectel_filestorage_share_v2",
}

func TestProviderConfiguresEveryResource(t *testing.T) {
	if len(kindMap) != len(ExternalNameConfigs) {
		t.Fatalf("got %d kinds, want %d", len(kindMap), len(ExternalNameConfigs))
	}
	seen := map[string]string{}
	for tf, kind := range kindMap {
		if other, ok := seen[kind]; ok {
			t.Errorf("kind %s is used by both %s and %s", kind, other, tf)
		}
		seen[kind] = tf
	}
	for name, pc := range map[string]func() *ujconfig.Provider{
		"cluster":    GetProvider,
		"namespaced": GetProviderNamespaced,
	} {
		t.Run(name, func(t *testing.T) {
			resources := pc().Resources
			if len(resources) != len(ExternalNameConfigs) {
				t.Fatalf("got %d resources, want %d", len(resources), len(ExternalNameConfigs))
			}
			for tf, kind := range kindMap {
				r, ok := resources[tf]
				if !ok {
					t.Errorf("%s is not configured", tf)
					continue
				}
				if r.ShortGroup != "" || r.Kind != kind {
					t.Errorf("%s: got %q/%s, want the root group and kind %s", tf, r.ShortGroup, r.Kind, kind)
				}
			}
		})
	}
}

// TestEveryTerraformResourceIsConfigured guards against a Terraform provider
// upgrade adding resources that are silently left out: every resource is
// either configured or excluded with a reason.
func TestEveryTerraformResourceIsConfigured(t *testing.T) {
	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata),
		ujconfig.WithIncludeList([]string{".*"}))
	for name := range pc.Resources {
		_, configured := ExternalNameConfigs[name]
		_, excluded := ExcludedResources[name]
		switch {
		case configured && excluded:
			t.Errorf("Terraform resource %s is both configured and excluded", name)
		case !configured && !excluded:
			t.Errorf("Terraform resource %s is neither configured nor excluded", name)
		}
	}
	for name := range ExcludedResources {
		if _, ok := pc.Resources[name]; !ok {
			t.Errorf("excluded resource %s does not exist in the Terraform provider", name)
		}
	}
}

// TestEmbeddedProviderMatchesSchema checks that the two embedded halves of the
// Terraform provider together serve exactly the resources of the schema the
// APIs are generated from. The Plugin Framework half is rebuilt in
// internal/tfprovider, so a resource added upstream must be added there.
func TestEmbeddedProviderMatchesSchema(t *testing.T) {
	sdk := tfprovider.SDK(tfProviderVersion)
	fw := tfprovider.ResourceNames(tfprovider.Framework(sdk))

	embedded := make([]string, 0, len(sdk.ResourcesMap)+len(fw))
	for name := range sdk.ResourcesMap {
		if fw[name] {
			t.Errorf("%s is served by both the SDKv2 and the Plugin Framework provider", name)
		}
		embedded = append(embedded, name)
	}
	for name := range fw {
		embedded = append(embedded, name)
	}
	sort.Strings(embedded)

	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata),
		ujconfig.WithIncludeList([]string{".*"}))
	inSchema := make([]string, 0, len(pc.Resources))
	for name := range pc.Resources {
		inSchema = append(inSchema, name)
	}
	sort.Strings(inSchema)

	if !slices.Equal(embedded, inSchema) {
		t.Errorf("embedded provider serves\n%v\nwhile config/schema.json lists\n%v", embedded, inSchema)
	}
}

func TestResourceSplit(t *testing.T) {
	sdk := tfprovider.SDK(tfProviderVersion)
	sdkResources, fwResources := splitResources(sdk, tfprovider.Framework(sdk))

	got := make([]string, len(fwResources))
	for i, name := range fwResources {
		got[i] = strings.TrimSuffix(name, "$")
	}
	sort.Strings(got)
	if !slices.Equal(got, frameworkResources) {
		t.Errorf("got Plugin Framework resources %v, want %v", got, frameworkResources)
	}
	if want := len(ExternalNameConfigs) - len(frameworkResources); len(sdkResources) != want {
		t.Errorf("got %d SDKv2 resources, want %d", len(sdkResources), want)
	}
}

func TestReferences(t *testing.T) {
	resources := GetProviderNamespaced().Resources
	cases := map[string]map[string]string{
		"selectel_vpc_network_v2": {
			"project_id": "selectel_vpc_project_v2",
		},
		"selectel_vpc_router_interface_v2": {
			"project_id": "selectel_vpc_project_v2",
			"router_id":  "selectel_vpc_router_v2",
			"subnet_id":  "selectel_vpc_network_subnet_v2",
			"port_id":    "selectel_vpc_port_v2",
		},
		"selectel_vpc_port_v2": {
			"project_id":         "selectel_vpc_project_v2",
			"network_id":         "selectel_vpc_network_v2",
			"fixed_ip.subnet_id": "selectel_vpc_network_subnet_v2",
			"security_group_ids": "selectel_vpc_secgroup_v2",
		},
		"selectel_vpc_secgroup_rule_v2": {
			"project_id":        "selectel_vpc_project_v2",
			"security_group_id": "selectel_vpc_secgroup_v2",
			"remote_group_id":   "selectel_vpc_secgroup_v2",
		},
		"selectel_iam_serviceuser_v1": {
			"role.project_id": "selectel_vpc_project_v2",
		},
		"selectel_iam_oidc_federation_group_mappings_v1": {
			"federation_id":                   "selectel_iam_oidc_federation_v1",
			"group_mapping.internal_group_id": "selectel_iam_group_v1",
		},
		"selectel_global_router_vpc_subnet_v1": {
			"network_id":   "selectel_global_router_vpc_network_v1",
			"os_subnet_id": "selectel_vpc_network_subnet_v2",
		},
		"selectel_global_router_static_route_v1": {
			"router_id": "selectel_global_router_router_v1",
		},
		"selectel_dbaas_postgresql_extension_v1": {
			"project_id":   "selectel_vpc_project_v2",
			"datastore_id": "selectel_dbaas_postgresql_datastore_v1",
			"database_id":  "selectel_dbaas_postgresql_database_v1",
		},
		"selectel_dbaas_kafka_acl_v1": {
			"project_id":   "selectel_vpc_project_v2",
			"datastore_id": "selectel_dbaas_kafka_datastore_v1",
			"user_id":      "selectel_dbaas_user_v1",
		},
		// A firewall applies to a datastore of any engine.
		"selectel_dbaas_firewall_v1": {
			"project_id": "selectel_vpc_project_v2",
		},
		"selectel_compute_volume_v3": {
			"project_id":       "selectel_vpc_project_v2",
			"image_id":         "selectel_compute_image_v2",
			"source_volume_id": "selectel_compute_volume_v3",
		},
		"selectel_filestorage_share_access_v2": {
			"project_id": "selectel_vpc_project_v2",
			"share_id":   "selectel_filestorage_share_v2",
		},
		"selectel_vpc_project_v2": {},
	}
	for res, want := range cases {
		r, ok := resources[res]
		if !ok {
			t.Fatalf("resource %s is not configured", res)
		}
		if len(r.References) != len(want) {
			t.Errorf("%s: got %d references, want %d", res, len(r.References), len(want))
		}
		for arg, target := range want {
			if got := r.References[arg].TerraformName; got != target {
				t.Errorf("%s.%s: got reference to %q, want %q", res, arg, got, target)
			}
		}
	}
}

// TestReferenceTablesAreConsistent checks that every reference names an
// argument that exists and a resource that is generated.
func TestReferenceTablesAreConsistent(t *testing.T) {
	resources := GetProviderNamespaced().Resources
	used := map[string]bool{}
	for name, r := range resources {
		for arg, ref := range r.References {
			used[arg] = true
			if _, ok := resources[ref.TerraformName]; !ok {
				t.Errorf("%s.%s refers to %s, which is not generated", name, arg, ref.TerraformName)
			}
			if !hasArgument(r.TerraformResource, arg) {
				t.Errorf("%s has no argument %s", name, arg)
			}
		}
	}
	for arg := range commonReferences {
		if !used[arg] {
			t.Errorf("common reference %s matches no resource", arg)
		}
	}
	for name := range resourceReferences {
		if _, ok := resources[name]; !ok {
			t.Errorf("references are configured for %s, which is not generated", name)
		}
	}
}

func TestExclusiveArgumentsAreNotLateInitialized(t *testing.T) {
	resources := GetProviderNamespaced().Resources
	cases := map[string][]string{
		"selectel_vpc_router_interface_v2":       {"port_id", "subnet_id"},
		"selectel_vpc_secgroup_rule_v2":          {"remote_group_id", "remote_ip_prefix"},
		"selectel_dbaas_postgresql_datastore_v1": {"flavor", "flavor_id"},
		"selectel_vpc_network_v2":                {},
	}
	for res, want := range cases {
		got := resources[res].LateInitializer.IgnoredFields
		if !slices.Equal(got, want) && (len(got) != 0 || len(want) != 0) {
			t.Errorf("%s: got ignored fields %v, want %v", res, got, want)
		}
	}
}

func TestExternalNames(t *testing.T) {
	ctx := context.Background()
	cases := map[string]struct {
		resource string
		params   map[string]any
		want     string
	}{
		"Keypair": {
			resource: "selectel_vpc_keypair_v2",
			params:   map[string]any{"user_id": "abc1bb378ac84e1234b869b77aadd2ab", "name": "deploy"},
			want:     "abc1bb378ac84e1234b869b77aadd2ab/deploy",
		},
		// The user is not resolved from its reference yet.
		"KeypairWithoutUser": {
			resource: "selectel_vpc_keypair_v2",
			params:   map[string]any{"name": "deploy"},
			want:     "",
		},
		// Server-assigned IDs are unknown until the object is created.
		"Project": {
			resource: "selectel_vpc_project_v2",
			params:   map[string]any{"name": "prod"},
			want:     "",
		},
		"Volume": {
			resource: "selectel_compute_volume_v3",
			params:   map[string]any{"name": "data", "size": 10},
			want:     "",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := ExternalNameConfigs[tc.resource]
			got, err := e.GetIDFn(ctx, "", tc.params, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("got ID %q, want %q", got, tc.want)
			}
			got, err = e.GetIDFn(ctx, "known", tc.params, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got != "known" {
				t.Errorf("got ID %q for a known external name", got)
			}
		})
	}
}

// TestNoLocalFiles checks that no argument lets a user make the provider read
// a file of its own filesystem.
func TestNoLocalFiles(t *testing.T) {
	for name, pc := range map[string]*ujconfig.Provider{
		"cluster":    GetProvider(),
		"namespaced": GetProviderNamespaced(),
	} {
		r, ok := pc.Resources[computeImage]
		if !ok {
			t.Fatalf("%s: resource %s is not configured", name, computeImage)
		}
		if _, ok := r.TerraformResource.Schema[attrLocalFilePath]; ok {
			t.Errorf("%s: %s must not have the %q argument", name, computeImage, attrLocalFilePath)
		}
		if _, ok := r.TerraformResource.Schema["image_source_url"]; !ok {
			t.Errorf("%s: %s must keep the image_source_url argument", name, computeImage)
		}
	}
}
