package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = &AgentRuntimeTiersResource{}

func NewAgentRuntimeTiersResource() resource.Resource { return &AgentRuntimeTiersResource{} }

// AgentRuntimeTiersResource owns the organization's Agent Runtime tiers. The
// organization always has tiers (built-in defaults until changed), so creating
// the resource replaces them and destroying it leaves them in place: the API
// refuses to drop a tier that an agent still names.
type AgentRuntimeTiersResource struct{ client *client.ClientWithResponses }
type AgentRuntimeTiersResourceModel struct {
	ID          types.String `tfsdk:"id"`
	DefaultTier types.String `tfsdk:"default_tier"`
	Tiers       types.List   `tfsdk:"tiers"`
}
type agentRuntimeTierModel struct {
	Name                      types.String  `tfsdk:"name"`
	CPURequest                types.Float64 `tfsdk:"cpu_request"`
	CPULimit                  types.Float64 `tfsdk:"cpu_limit"`
	MemoryRequestMiB          types.Int64   `tfsdk:"memory_request_mib"`
	MemoryLimitMiB            types.Int64   `tfsdk:"memory_limit_mib"`
	Pooled                    types.Bool    `tfsdk:"pooled"`
	WorkspaceGiB              types.Int64   `tfsdk:"workspace_gib"`
	EffectiveMemoryRequestMiB types.Int64   `tfsdk:"effective_memory_request_mib"`
	EffectiveMemoryLimitMiB   types.Int64   `tfsdk:"effective_memory_limit_mib"`
	WarmSpares                types.Int64   `tfsdk:"warm_spares"`
}

var agentRuntimeTierType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"name": types.StringType, "cpu_request": types.Float64Type, "cpu_limit": types.Float64Type,
	"memory_request_mib": types.Int64Type, "memory_limit_mib": types.Int64Type,
	"pooled": types.BoolType, "workspace_gib": types.Int64Type,
	"effective_memory_request_mib": types.Int64Type, "effective_memory_limit_mib": types.Int64Type,
	"warm_spares": types.Int64Type,
}}

var agentRuntimeTiersAttrSpec = []AttrSpec{
	{TFName: "default_tier", JSONName: "defaultTier", Kind: Scalar},
	{TFName: "tiers", JSONName: "tiers", Kind: List, Children: []AttrSpec{
		{TFName: "name", JSONName: "name", Kind: Scalar},
		{TFName: "cpu_request", JSONName: "cpuRequest", Kind: Scalar},
		{TFName: "cpu_limit", JSONName: "cpuLimit", Kind: Scalar},
		{TFName: "memory_request_mib", JSONName: "memoryRequestMiB", Kind: Scalar},
		{TFName: "memory_limit_mib", JSONName: "memoryLimitMiB", Kind: Scalar},
		{TFName: "pooled", JSONName: "pooled", Kind: Scalar},
		{TFName: "workspace_gib", JSONName: "workspaceGiB", Kind: Scalar},
	}},
}

func (r *AgentRuntimeTiersResource) AttrSpecs() []AttrSpec { return agentRuntimeTiersAttrSpec }
func (r *AgentRuntimeTiersResource) APIShape() any         { return client.GetAgentRuntimeTiersResponse{} }
func (r *AgentRuntimeTiersResource) KnownIntentionallySkipped() []string {
	return []string{
		// Set by the deployment, not the organization: the size a tier without workspace_gib gets.
		"defaultWorkspaceGiB",
	}
}
func (r *AgentRuntimeTiersResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_agent_runtime_tiers"
}
func (r *AgentRuntimeTiersResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The organization's CPU and memory tiers for Agent Runtime runs, which `archestra_agent` selects with `runtime.tier` and `runtime.max_tier`. The organization always has tiers (`S`, `M` and `L` until changed): creating this resource replaces them, and destroying it leaves them as they are. A tier that an agent uses cannot be removed. Requires an administrator.",
		Attributes: map[string]schema.Attribute{
			"id":           schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Organization ID."},
			"default_tier": schema.StringAttribute{Required: true, Validators: []validator.String{stringvalidator.LengthBetween(1, 32)}, MarkdownDescription: "Name of the tier a run gets when its agent names none."},
			"tiers": schema.ListNestedAttribute{
				Required:            true,
				Validators:          []validator.List{listvalidator.SizeBetween(1, 12)},
				MarkdownDescription: "Tiers offered to agents, with unique names.",
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"name":                         schema.StringAttribute{Required: true, Validators: []validator.String{stringvalidator.LengthBetween(1, 32)}, MarkdownDescription: "Tier name, matched without regard to case."},
					"cpu_request":                  schema.Float64Attribute{Required: true, Validators: []validator.Float64{float64validator.Between(0.1, 256)}, MarkdownDescription: "CPU cores requested for a run."},
					"cpu_limit":                    schema.Float64Attribute{Optional: true, Validators: []validator.Float64{float64validator.Between(0.1, 256)}, MarkdownDescription: "CPU core limit; unset leaves CPU unlimited."},
					"memory_request_mib":           schema.Int64Attribute{Optional: true, Validators: []validator.Int64{int64validator.AtLeast(1)}, MarkdownDescription: "Memory request in MiB; unset derives it from the CPU request."},
					"memory_limit_mib":             schema.Int64Attribute{Optional: true, Validators: []validator.Int64{int64validator.AtLeast(1)}, MarkdownDescription: "Memory limit in MiB; unset derives it from the CPU and memory requests."},
					"pooled":                       schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false), MarkdownDescription: "Whether the tier keeps spare containers ready for its runs."},
					"workspace_gib":                schema.Int64Attribute{Optional: true, Validators: []validator.Int64{int64validator.AtLeast(1)}, MarkdownDescription: "Size of a run's workspace volume in GiB; unset follows the deployment's default."},
					"effective_memory_request_mib": schema.Int64Attribute{Computed: true, MarkdownDescription: "Memory request in MiB in effect."},
					"effective_memory_limit_mib":   schema.Int64Attribute{Computed: true, MarkdownDescription: "Memory limit in MiB in effect."},
					"warm_spares":                  schema.Int64Attribute{Computed: true, MarkdownDescription: "Spare containers the tier keeps ready."},
				}},
			},
		},
	}
}
func (r *AgentRuntimeTiersResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = resourceClient(req, resp)
}
func (r *AgentRuntimeTiersResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data AgentRuntimeTiersResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
func (r *AgentRuntimeTiersResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data AgentRuntimeTiersResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if data.ID.IsNull() || data.ID.IsUnknown() || data.ID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}
	r.read(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
func (r *AgentRuntimeTiersResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data AgentRuntimeTiersResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
func (r *AgentRuntimeTiersResource) Delete(_ context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning("Agent Runtime tiers left in place", "The organization always has Agent Runtime tiers. Terraform stopped managing them; they are unchanged.")
}
func (r *AgentRuntimeTiersResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// save sends every field: an omitted memory or workspace value keeps the old
// one, so unset ones go as null, and cpuLimit is required (null means unlimited).
func (r *AgentRuntimeTiersResource) save(ctx context.Context, data *AgentRuntimeTiersResourceModel, diags *diag.Diagnostics) {
	var tiers []agentRuntimeTierModel
	diags.Append(data.Tiers.ElementsAs(ctx, &tiers, false)...)
	if diags.HasError() {
		return
	}
	type settings struct {
		Tiers       []map[string]any `json:"tiers"`
		DefaultTier string           `json:"defaultTier"`
	}
	body := struct {
		AgentRuntimeTiers settings `json:"agentRuntimeTiers"`
	}{settings{Tiers: make([]map[string]any, 0, len(tiers)), DefaultTier: data.DefaultTier.ValueString()}}
	for _, tier := range tiers {
		body.AgentRuntimeTiers.Tiers = append(body.AgentRuntimeTiers.Tiers, map[string]any{
			"name":             tier.Name.ValueString(),
			"cpuRequest":       tier.CPURequest.ValueFloat64(),
			"cpuLimit":         tier.CPULimit.ValueFloat64Pointer(),
			"memoryRequestMiB": tier.MemoryRequestMiB.ValueInt64Pointer(),
			"memoryLimitMiB":   tier.MemoryLimitMiB.ValueInt64Pointer(),
			"pooled":           tier.Pooled.ValueBool(),
			"workspaceGiB":     tier.WorkspaceGiB.ValueInt64Pointer(),
		})
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		diags.AddError("Request Encoding Failed", err.Error())
		return
	}
	result, err := r.client.UpdateAgentSettingsWithBodyWithResponse(ctx, "application/json", bytes.NewReader(encoded))
	if err != nil {
		diags.AddError("API Error", err.Error())
		return
	}
	if result.StatusCode() != 200 {
		diags.AddError("Agent Runtime Tiers Request Failed", fmt.Sprintf("API returned status %d: %s", result.StatusCode(), result.Body))
		return
	}
	// The save answers with the organization, which holds the tiers as stored;
	// the tiers in effect come from their own endpoint.
	var organization struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(result.Body, &organization); err != nil || organization.ID == "" {
		diags.AddError("Invalid API Response", "The saved organization has no id.")
		return
	}
	data.ID = types.StringValue(organization.ID)
	r.read(ctx, data, diags)
}

func (r *AgentRuntimeTiersResource) read(ctx context.Context, data *AgentRuntimeTiersResourceModel, diags *diag.Diagnostics) {
	result, err := r.client.GetAgentRuntimeTiersWithResponse(ctx)
	if err != nil {
		diags.AddError("API Error", err.Error())
		return
	}
	if result.StatusCode() != 200 {
		diags.AddError("Agent Runtime Tiers Request Failed", fmt.Sprintf("API returned status %d: %s", result.StatusCode(), result.Body))
		return
	}
	r.flatten(ctx, data, result.Body, diags)
}

// flatten keeps the configured tier order: the API returns tiers smallest first.
func (r *AgentRuntimeTiersResource) flatten(ctx context.Context, data *AgentRuntimeTiersResourceModel, body []byte, diags *diag.Diagnostics) {
	var wire struct {
		DefaultTier string `json:"defaultTier"`
		Tiers       []struct {
			Name                     string   `json:"name"`
			CPURequest               float64  `json:"cpuRequest"`
			CPULimit                 *float64 `json:"cpuLimit"`
			MemoryRequestMiB         int64    `json:"memoryRequestMiB"`
			MemoryLimitMiB           int64    `json:"memoryLimitMiB"`
			MemoryRequestMiBOverride *int64   `json:"memoryRequestMiBOverride"`
			MemoryLimitMiBOverride   *int64   `json:"memoryLimitMiBOverride"`
			Pooled                   bool     `json:"pooled"`
			WarmSpares               int64    `json:"warmSpares"`
			WorkspaceGiB             *int64   `json:"workspaceGiB"`
		} `json:"tiers"`
	}
	if err := json.Unmarshal(body, &wire); err != nil {
		diags.AddError("Invalid API Response", err.Error())
		return
	}
	order := map[string]int{}
	if !data.Tiers.IsNull() && !data.Tiers.IsUnknown() {
		var prior []agentRuntimeTierModel
		diags.Append(data.Tiers.ElementsAs(ctx, &prior, false)...)
		for i, tier := range prior {
			order[strings.ToLower(tier.Name.ValueString())] = i
		}
	}
	type positioned struct {
		pos   int
		value attr.Value
	}
	tiers := make([]positioned, len(wire.Tiers))
	for i, tier := range wire.Tiers {
		pos, ok := order[strings.ToLower(tier.Name)]
		if !ok {
			pos = len(order) + i
		}
		tiers[i] = positioned{pos, types.ObjectValueMust(agentRuntimeTierType.AttrTypes, map[string]attr.Value{
			"name":                         types.StringValue(tier.Name),
			"cpu_request":                  types.Float64Value(tier.CPURequest),
			"cpu_limit":                    types.Float64PointerValue(tier.CPULimit),
			"memory_request_mib":           types.Int64PointerValue(tier.MemoryRequestMiBOverride),
			"memory_limit_mib":             types.Int64PointerValue(tier.MemoryLimitMiBOverride),
			"pooled":                       types.BoolValue(tier.Pooled),
			"workspace_gib":                types.Int64PointerValue(tier.WorkspaceGiB),
			"effective_memory_request_mib": types.Int64Value(tier.MemoryRequestMiB),
			"effective_memory_limit_mib":   types.Int64Value(tier.MemoryLimitMiB),
			"warm_spares":                  types.Int64Value(tier.WarmSpares),
		})}
	}
	sort.SliceStable(tiers, func(i, j int) bool { return tiers[i].pos < tiers[j].pos })
	values := make([]attr.Value, len(tiers))
	for i, tier := range tiers {
		values[i] = tier.value
	}
	list, d := types.ListValue(agentRuntimeTierType, values)
	diags.Append(d...)
	data.Tiers = list
	data.DefaultTier = types.StringValue(wire.DefaultTier)
}
