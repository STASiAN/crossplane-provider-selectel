package tfprovider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfsdkv2 "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/terraform-providers/terraform-provider-selectel/selectel"
)

func TestFrameworkProvider(t *testing.T) {
	ctx := context.Background()
	sdk := SDK("test")
	fw := Framework(sdk)

	var schemaResp provider.SchemaResponse
	fw.Schema(ctx, provider.SchemaRequest{}, &schemaResp)
	if len(schemaResp.Schema.Attributes) != len(sdk.Schema) {
		t.Errorf("got %d provider attributes, want the %d of the SDKv2 provider", len(schemaResp.Schema.Attributes), len(sdk.Schema))
	}
	for name := range sdk.Schema {
		if _, ok := schemaResp.Schema.Attributes[name]; !ok {
			t.Errorf("provider attribute %s is missing", name)
		}
	}

	// The Framework provider cannot be configured before the SDKv2 one.
	var unconfigured provider.ConfigureResponse
	fw.Configure(ctx, provider.ConfigureRequest{}, &unconfigured)
	if !unconfigured.Diagnostics.HasError() {
		t.Error("the Framework provider is configured without the SDKv2 provider")
	}

	diags := sdk.Configure(ctx, tfsdkv2.NewResourceConfigRaw(map[string]any{
		"auth_url":    "https://cloud.api.selcloud.ru/identity/v3/",
		"auth_region": "ru-9",
		"domain_name": "123456",
		"username":    "crossplane",
		"password":    "s3cret",
	}))
	if diags.HasError() {
		t.Fatal(diags)
	}
	var configured provider.ConfigureResponse
	fw.Configure(ctx, provider.ConfigureRequest{}, &configured)
	if configured.Diagnostics.HasError() {
		t.Fatal(configured.Diagnostics)
	}
	if configured.ResourceData != sdk.Meta() {
		t.Error("the Framework resources do not get the client of the SDKv2 provider")
	}
	if _, ok := configured.ResourceData.(*selectel.Config); !ok {
		t.Errorf("got resource data %T, want *selectel.Config", configured.ResourceData)
	}

	// Every resource accepts that client.
	for _, fn := range fw.Resources(ctx) {
		r := fn()
		var meta resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: typeName}, &meta)
		var resp resource.ConfigureResponse
		r.(resource.ResourceWithConfigure).Configure(ctx, resource.ConfigureRequest{ProviderData: configured.ResourceData}, &resp)
		if resp.Diagnostics.HasError() {
			t.Errorf("%s: %v", meta.TypeName, resp.Diagnostics)
		}
	}
}

func TestResourceNames(t *testing.T) {
	got := ResourceNames(Framework(SDK("test")))
	for _, name := range []string{
		"selectel_compute_volume_v3",
		"selectel_compute_image_v2",
		"selectel_compute_image_access_v2",
		"selectel_compute_image_access_accept_v2",
		"selectel_filestorage_share_v2",
		"selectel_filestorage_share_access_v2",
	} {
		if !got[name] {
			t.Errorf("%s is not served", name)
		}
	}
	if len(got) != 6 {
		t.Errorf("got %d resources, want 6: %v", len(got), got)
	}
}

// fakeResource records whether it was read.
type fakeResource struct {
	resource.Resource
	read bool
}

func (f *fakeResource) Read(_ context.Context, _ resource.ReadRequest, _ *resource.ReadResponse) {
	f.read = true
}

func TestGuardedRead(t *testing.T) {
	ctx := context.Background()
	sch := rschema.Schema{Attributes: map[string]rschema.Attribute{
		"id":   rschema.StringAttribute{Computed: true},
		"name": rschema.StringAttribute{Required: true},
	}}
	typ := sch.Type().TerraformType(ctx)
	state := func(id any) tfsdk.State {
		return tfsdk.State{Schema: sch, Raw: tftypes.NewValue(typ, map[string]tftypes.Value{
			"id":   tftypes.NewValue(tftypes.String, id),
			"name": tftypes.NewValue(tftypes.String, "volume"),
		})}
	}

	cases := map[string]struct {
		id       any
		wantRead bool
	}{
		"NullID":  {id: nil, wantRead: false},
		"EmptyID": {id: "", wantRead: false},
		"KnownID": {id: "0a1b2c3d", wantRead: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			inner := &fakeResource{}
			g := guard(func() resource.Resource { return inner })()
			resp := &resource.ReadResponse{State: state(tc.id)}
			g.Read(ctx, resource.ReadRequest{State: state(tc.id)}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if inner.read != tc.wantRead {
				t.Errorf("got read=%v, want %v", inner.read, tc.wantRead)
			}
			if removed := resp.State.Raw.IsNull(); removed == tc.wantRead {
				t.Errorf("got state removed=%v, want %v", removed, !tc.wantRead)
			}
		})
	}
}
