package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// planOrganizationModelPool plans what the API derives from the default model
// pool: picking one replaces the default model, key and router, and picking any
// of those leaves the pool.
func planOrganizationModelPool(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if resp.Diagnostics.HasError() || req.Plan.Raw.IsNull() || req.State.Raw.IsNull() {
		return
	}
	pool := path.Root("default_model_pool_id")
	var selected, previous types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, pool, &selected)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, pool, &previous)...)
	if resp.Diagnostics.HasError() || selected.Equal(previous) {
		return
	}
	for _, name := range []string{"default_model_id", "default_llm_api_key_id", "default_auto_router_id"} {
		if !selected.IsNull() {
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root(name), types.StringUnknown())...)
			continue
		}
		var configured types.String
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(name), &configured)...)
		if !configured.IsNull() {
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, pool, types.StringNull())...)
		}
	}
}
