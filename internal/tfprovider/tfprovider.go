// Package tfprovider embeds the Selectel Terraform provider.
//
// Upstream serves two providers behind a terraform-plugin-mux server: an SDKv2
// provider with most of the resources and a Plugin Framework provider with the
// newer ones. Upjet talks to the two kinds of resources through different
// clients, so it needs the two providers separately. The SDKv2 provider is
// public upstream; the Plugin Framework one is not exported (only the muxed
// server is), so this package rebuilds it from the public resource
// constructors.
package tfprovider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/terraform-providers/terraform-provider-selectel/selectel"
	"github.com/terraform-providers/terraform-provider-selectel/selectel/blockstorage"
	"github.com/terraform-providers/terraform-provider-selectel/selectel/filestorage"
	"github.com/terraform-providers/terraform-provider-selectel/selectel/images"
)

// typeName is the provider type name and the prefix of every resource name.
const typeName = "selectel"

// SDK returns a new, unconfigured instance of the SDKv2 provider.
func SDK(version string) *sdkschema.Provider {
	return selectel.Provider(version)
}

// Framework returns the Plugin Framework provider that shares the
// configuration of the given SDKv2 provider, as the upstream one does: the
// SDKv2 provider must be configured before the Framework provider is.
func Framework(sdk *sdkschema.Provider) provider.Provider {
	return &frameworkProvider{sdk: sdk}
}

type frameworkProvider struct {
	sdk *sdkschema.Provider
}

func (p *frameworkProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = typeName
}

// Schema mirrors the SDKv2 provider schema, whose attributes are all strings.
// Every attribute is optional here: the SDKv2 provider, which is configured
// first, is the one that reads them.
func (p *frameworkProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	attrs := make(map[string]providerschema.Attribute, len(p.sdk.Schema))
	for name, s := range p.sdk.Schema {
		attrs[name] = providerschema.StringAttribute{
			Optional:    true,
			Sensitive:   s.Sensitive,
			Description: s.Description,
		}
	}
	resp.Schema = providerschema.Schema{Attributes: attrs}
}

func (p *frameworkProvider) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	config, ok := p.sdk.Meta().(*selectel.Config)
	if !ok {
		resp.Diagnostics.AddError("SDKv2 provider is not configured",
			"The framework provider uses the Config of the SDKv2 provider, which must be configured first.")
		return
	}
	resp.ResourceData = config
	resp.DataSourceData = config
}

// Resources lists the Plugin Framework resources of the upstream provider.
func (p *frameworkProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		guard(blockstorage.NewVolumeResource),
		guard(filestorage.NewShareResource),
		guard(filestorage.NewShareAccessResource),
		guard(images.NewImageResource),
		guard(images.NewAccessResource),
		guard(images.NewAccessAcceptResource),
	}
}

// ResourceNames returns the Terraform names of the resources of a Plugin
// Framework provider.
func ResourceNames(p provider.Provider) map[string]bool {
	ctx := context.Background()
	var meta provider.MetadataResponse
	p.Metadata(ctx, provider.MetadataRequest{}, &meta)
	names := map[string]bool{}
	for _, fn := range p.Resources(ctx) {
		var resp resource.MetadataResponse
		fn().Metadata(ctx, resource.MetadataRequest{ProviderTypeName: meta.TypeName}, &resp)
		names[resp.TypeName] = true
	}
	return names
}

// DataSources is empty: data sources are not managed resources.
func (p *frameworkProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}
