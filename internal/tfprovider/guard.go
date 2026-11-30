package tfprovider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// guard wraps the constructor of a Plugin Framework resource so that a state
// without an ID reads as "the object does not exist".
//
// Terraform never reads a resource before it has created or imported it, so
// the upstream Read implementations assume `id` is set. Upjet does: it
// observes a managed resource before creating it, with a state rebuilt from
// the desired parameters, in which `id` is unknown until the external name is.
// Every upstream resource sets `id` once the object exists, so such a state
// never stands for an existing object and the API is not asked about an empty
// ID.
func guard(fn func() resource.Resource) func() resource.Resource {
	return func() resource.Resource {
		return &guarded{Resource: fn()}
	}
}

// guarded forwards everything to the wrapped resource. The optional
// interfaces below are the ones the upstream resources implement; forwarding
// is a no-op for a resource that does not implement one of them.
type guarded struct {
	resource.Resource
}

var (
	_ resource.ResourceWithConfigure      = (*guarded)(nil)
	_ resource.ResourceWithImportState    = (*guarded)(nil)
	_ resource.ResourceWithValidateConfig = (*guarded)(nil)
	_ resource.ResourceWithModifyPlan     = (*guarded)(nil)
)

func (g *guarded) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var id types.String
	if diags := req.State.GetAttribute(ctx, path.Root("id"), &id); !diags.HasError() && !id.IsUnknown() && id.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}
	g.Resource.Read(ctx, req, resp)
}

func (g *guarded) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if r, ok := g.Resource.(resource.ResourceWithConfigure); ok {
		r.Configure(ctx, req, resp)
	}
}

func (g *guarded) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if r, ok := g.Resource.(resource.ResourceWithImportState); ok {
		r.ImportState(ctx, req, resp)
		return
	}
	resp.Diagnostics.AddError("Import is not supported", "The resource does not support import.")
}

func (g *guarded) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	if r, ok := g.Resource.(resource.ResourceWithValidateConfig); ok {
		r.ValidateConfig(ctx, req, resp)
	}
}

func (g *guarded) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if r, ok := g.Resource.(resource.ResourceWithModifyPlan); ok {
		r.ModifyPlan(ctx, req, resp)
	}
}
