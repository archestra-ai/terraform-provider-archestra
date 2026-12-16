package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var (
	_ resource.ResourceWithImportState = &BuiltInAgentResource{}
	_ resource.ResourceWithModifyPlan  = &BuiltInAgentResource{}
)

func NewBuiltInAgentResource() resource.Resource { return &BuiltInAgentResource{} }

// BuiltInAgentResource owns the settings the API accepts on a built-in agent:
// its provider key, model, system prompt and labels, and the direct grants on
// it. The platform makes the agent and refuses every other change and its
// deletion, so creating the resource adopts the agent and destroying it leaves
// the agent in place.
type BuiltInAgentResource struct{ client *client.ClientWithResponses }

type BuiltInAgentResourceModel struct {
	ID           types.String      `tfsdk:"id"`
	Name         types.String      `tfsdk:"name"`
	DisplayName  types.String      `tfsdk:"display_name"`
	SystemPrompt types.String      `tfsdk:"system_prompt"`
	LlmApiKeyId  types.String      `tfsdk:"llm_api_key_id"`
	ModelId      types.String      `tfsdk:"model_id"`
	Labels       []AgentLabelModel `tfsdk:"labels"`
	Permissions  types.Set         `tfsdk:"permissions"`
}

var builtInAgentAttrSpec = []AttrSpec{
	// Selects the agent; never sent.
	{TFName: "name", Kind: Synthetic},
	// Written through the agent's permission policy, not the agent update.
	{TFName: "permissions", Kind: Synthetic},
	{TFName: "system_prompt", JSONName: "systemPrompt", Kind: Scalar},
	{TFName: "llm_api_key_id", JSONName: "llmApiKeyId", Kind: Scalar},
	{TFName: "model_id", JSONName: "modelId", Kind: Scalar},
	{
		TFName: "labels", JSONName: "labels", Kind: Set,
		Children: []AttrSpec{
			{TFName: "key", JSONName: "key", Kind: Scalar},
			{TFName: "value", JSONName: "value", Kind: Scalar},
		},
	},
}

func (r *BuiltInAgentResource) AttrSpecs() []AttrSpec { return builtInAgentAttrSpec }

func (r *BuiltInAgentResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_built_in_agent"
}

func (r *BuiltInAgentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The provider key, model, system prompt, labels and direct grants of a built-in agent, such as the one that generates chat titles. The platform makes built-in agents and owns everything else about them: creating this resource adopts the agent, and destroying it leaves the agent and its settings as they are.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Agent ID."},
			"name": schema.StringAttribute{
				Required:            true,
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				MarkdownDescription: "Identifier of the built-in agent, the `name` in `built_in_agent_config` of the `archestra_agent` data source, such as `chat-title-generation-subagent`.",
			},
			"display_name": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Name the app shows for the agent."},
			"system_prompt": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				MarkdownDescription: "System prompt of the agent; unset keeps the prompt it has.",
			},
			"llm_api_key_id": schema.StringAttribute{
				Optional:            true,
				Validators:          []validator.String{stringvalidator.AlsoRequires(path.MatchRoot("model_id"))},
				MarkdownDescription: "ID of the LLM provider API key the agent uses; unset follows the organization's default. Set together with `model_id`.",
			},
			"model_id": schema.StringAttribute{
				Optional:            true,
				Validators:          []validator.String{stringvalidator.AlsoRequires(path.MatchRoot("llm_api_key_id"))},
				MarkdownDescription: "Database UUID of the model the agent uses, the `id` of an `archestra_model`; unset follows the organization's default. Set together with `llm_api_key_id`.",
			},
			"permissions": nonAtomicPermissionsAttribute(),
			"labels": schema.SetNestedAttribute{
				Optional:            true,
				MarkdownDescription: "Key/value labels on the agent. The organization's `iac_managed_label` among them makes the agent read-only in the app.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"key":   schema.StringAttribute{Required: true, MarkdownDescription: "Label key."},
						"value": schema.StringAttribute{Required: true, MarkdownDescription: "Label value."},
					},
				},
			},
		},
	}
}

func (r *BuiltInAgentResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = resourceClient(req, resp)
}

func (r *BuiltInAgentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	defer finishParentCreate(ctx, r.client, "agent", "id", resp)
	var data BuiltInAgentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := r.idByName(ctx, data.Name.ValueString(), &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	priorNull := tftypes.NewValue(req.Plan.Schema.Type().TerraformType(ctx), nil)
	patch := MergePatch(ctx, req.Plan.Raw, priorNull, builtInAgentAttrSpec, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	// The agent already exists: an unset key, model or label set is cleared, so
	// the agent matches the configuration from the first apply.
	for _, field := range []string{"llmApiKeyId", "modelId", "labels"} {
		if _, set := patch[field]; !set {
			patch[field] = nil
		}
	}
	r.save(ctx, id, patch, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resolveInitialGrants(&data.Permissions)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BuiltInAgentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data BuiltInAgentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id, err := uuid.Parse(data.ID.ValueString())
	if err != nil {
		resp.State.RemoveResource(ctx)
		return
	}
	result, err := r.client.GetAgentWithResponse(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to read built-in agent: %s", err))
		return
	}
	if result.JSON404 != nil {
		resp.State.RemoveResource(ctx)
		return
	}
	if result.JSON200 == nil {
		resp.Diagnostics.AddError("Unexpected API Response", fmt.Sprintf("Expected 200 OK, got status %d", result.StatusCode()))
		return
	}
	r.flatten(&data, result.Body, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	readParentPermissions(ctx, r.client, "agent", data.ID.ValueString(), &data.Permissions, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BuiltInAgentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	finishPermissions := beginParentPermissionUpdate(ctx, r.client, "agent", "id", req, resp)
	if resp.Diagnostics.HasError() {
		return
	}
	defer finishPermissions()
	var data, state BuiltInAgentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id, err := uuid.Parse(state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", fmt.Sprintf("Unable to parse agent ID: %s", err))
		return
	}
	patch := MergePatch(ctx, req.Plan.Raw, req.State.Raw, builtInAgentAttrSpec, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	// Only the grants changed: finishPermissions writes them.
	if len(patch) == 0 {
		resp.State = req.State
		return
	}
	r.save(ctx, id, patch, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	// Grants a reader could not see stay unset; finishPermissions writes any change.
	resolveInitialGrants(&data.Permissions)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BuiltInAgentResource) Delete(_ context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning("Built-in agent left in place", "Built-in agents cannot be deleted. Terraform stopped managing the agent; its provider key, model, system prompt, labels and grants are unchanged.")
}

// Reading the grants must not turn unchanged settings into an update.
func (r *BuiltInAgentResource) ModifyPlan(_ context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	preserveManagedNoopPlan(req, resp)
}

// ImportState takes the built-in identifier (the same value as `name`) or the
// agent ID; Read fills in the rest and refuses an ordinary agent.
func (r *BuiltInAgentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		id = r.idByName(ctx, req.ID, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id.String())...)
}

func (r *BuiltInAgentResource) save(ctx context.Context, id uuid.UUID, patch map[string]any, data *BuiltInAgentResourceModel, diags *diag.Diagnostics) {
	// The API takes a label list, never null: no labels is an empty list.
	if labels, sent := patch["labels"]; sent && labels == nil {
		patch["labels"] = []any{}
	}
	_, labelsSent := patch["labels"]
	planned := data.Labels
	LogPatch(ctx, "archestra_built_in_agent", patch, builtInAgentAttrSpec)
	body, err := json.Marshal(patch)
	if err != nil {
		diags.AddError("Marshal Error", fmt.Sprintf("unable to marshal merge patch: %s", err))
		return
	}
	result, err := r.client.UpdateAgentWithBodyWithResponse(ctx, id, "application/json", bytes.NewReader(body))
	if err != nil {
		diags.AddError("API Error", fmt.Sprintf("Unable to update built-in agent: %s", err))
		return
	}
	if result.JSON200 == nil {
		diags.AddError("Unexpected API Response", fmt.Sprintf("Expected 200 OK, got status %d: %s", result.StatusCode(), string(result.Body)))
		return
	}
	r.flatten(data, result.Body, diags)
	// A release that does not take labels on a built-in agent drops them
	// without an error; say so instead of reporting an inconsistent result.
	if labelsSent && !diags.HasError() && !sameAgentLabels(planned, data.Labels) {
		diags.AddAttributeError(
			path.Root("labels"),
			"Labels not supported on built-in agents",
			"This Archestra release did not save the labels of the built-in agent. Upgrade Archestra, or remove labels.",
		)
	}
}

// sameAgentLabels compares two label sets by key and value, in any order.
func sameAgentLabels(a, b []AgentLabelModel) bool {
	if len(a) != len(b) {
		return false
	}
	values := make(map[string]string, len(a))
	for _, label := range a {
		values[label.Key.ValueString()] = label.Value.ValueString()
	}
	for _, label := range b {
		if value, ok := values[label.Key.ValueString()]; !ok || value != label.Value.ValueString() {
			return false
		}
	}
	return true
}

func (r *BuiltInAgentResource) flatten(data *BuiltInAgentResourceModel, body []byte, diags *diag.Diagnostics) {
	agent := parseAgentResponse(body, diags)
	if agent == nil {
		return
	}
	name := builtInAgentName(agent.BuiltInAgentConfig)
	if name == "" {
		diags.AddError("Not a Built-In Agent", fmt.Sprintf("Agent %s (%q) is not a built-in agent. Manage it with `archestra_agent`.", agent.Id, agent.Name))
		return
	}
	data.ID = types.StringValue(agent.Id.String())
	data.Name = types.StringValue(name)
	data.DisplayName = types.StringValue(agent.Name)
	data.SystemPrompt = types.StringPointerValue(agent.SystemPrompt)
	data.LlmApiKeyId = types.StringNull()
	if agent.LlmApiKeyId != nil {
		data.LlmApiKeyId = types.StringValue(agent.LlmApiKeyId.String())
	}
	data.ModelId = types.StringNull()
	if agent.ModelId != nil {
		data.ModelId = types.StringValue(agent.ModelId.String())
	}
	data.Labels = flattenAgentLabels(data.Labels, agent.Labels)
}

// idByName finds the built-in agent with the given identifier. The listing
// has no filter for it, so every built-in agent is read.
func (r *BuiltInAgentResource) idByName(ctx context.Context, name string, diags *diag.Diagnostics) uuid.UUID {
	limit, offset := 100, 0
	kind := client.GetAgentsParamsAgentType("agent")
	// Only the built-in agents: an organization can have tens of thousands of
	// ordinary ones, and paging through them all times out.
	scope := client.GetAgentsParamsScopeBuiltIn
	var found []string
	for {
		response, err := r.client.GetAgentsWithResponse(ctx, &client.GetAgentsParams{AgentType: &kind, Scope: &scope, Limit: &limit, Offset: &offset})
		if err != nil {
			diags.AddError("API Error", fmt.Sprintf("Unable to list agents: %s", err))
			return uuid.Nil
		}
		if response.StatusCode() != 200 {
			diags.AddError("Unexpected API Response", fmt.Sprintf("Agent listing returned status %d: %s", response.StatusCode(), string(response.Body)))
			return uuid.Nil
		}
		var page struct {
			Data []struct {
				ID                 uuid.UUID        `json:"id"`
				BuiltInAgentConfig *json.RawMessage `json:"builtInAgentConfig"`
			} `json:"data"`
			Pagination struct {
				HasNext bool `json:"hasNext"`
			} `json:"pagination"`
		}
		if err := json.Unmarshal(response.Body, &page); err != nil {
			diags.AddError("Invalid API Response", err.Error())
			return uuid.Nil
		}
		for _, row := range page.Data {
			builtIn := builtInAgentName(row.BuiltInAgentConfig)
			if builtIn == name {
				return row.ID
			}
			if builtIn != "" {
				found = append(found, builtIn)
			}
		}
		if !page.Pagination.HasNext || len(page.Data) == 0 {
			break
		}
		offset += limit
	}
	sort.Strings(found)
	diags.AddError("Built-In Agent Not Found", fmt.Sprintf("No built-in agent is named %q. This organization has: %s.", name, strings.Join(found, ", ")))
	return uuid.Nil
}

// builtInAgentName returns the identifier in an agent's built-in metadata, or
// "" for an ordinary agent.
func builtInAgentName(config *json.RawMessage) string {
	if config == nil {
		return ""
	}
	var parsed struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(*config, &parsed); err != nil {
		return ""
	}
	return parsed.Name
}
