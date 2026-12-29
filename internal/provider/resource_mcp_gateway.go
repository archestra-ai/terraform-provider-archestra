package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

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

var _ resource.Resource = &McpGatewayResource{}
var _ resource.ResourceWithImportState = &McpGatewayResource{}

func NewMcpGatewayResource() resource.Resource { return &McpGatewayResource{} }

type McpGatewayResource struct {
	agentType string
	client    *client.ClientWithResponses
}

// McpGatewayResourceModel is the schema for an Archestra MCP gateway. The
// gateway exposes a unified MCP endpoint backed by tool installations and
// optional knowledge sources.
type McpGatewayResourceModel struct {
	ModelPoolID           types.String `tfsdk:"model_pool_id"`
	SubagentLoadBalancing types.Object `tfsdk:"subagent_load_balancing"`
	AutoRouterID          types.String `tfsdk:"auto_router_id"`
	GithubActionsAccess   types.Object `tfsdk:"github_actions_access"`
	SubagentIDs           types.Set    `tfsdk:"subagent_ids"`
	RemoteAgentIDs        types.Set    `tfsdk:"remote_agent_ids"`
	ExcludedSubagentIDs   types.Set    `tfsdk:"excluded_subagent_ids"`
	ExcludedConnectorIDs  types.Set    `tfsdk:"excluded_connector_ids"`
	Tools                 types.Set    `tfsdk:"tools"`
	ExcludedToolIDs       types.Set    `tfsdk:"excluded_tool_ids"`
	Skills                types.Object `tfsdk:"skills"`

	InitialGrants              types.Set    `tfsdk:"permissions"`
	AuthorEmail                types.String `tfsdk:"author_email"`
	CreatedBy                  types.String `tfsdk:"created_by"`
	CreatedByServiceAccountId  types.String `tfsdk:"created_by_service_account_id"`
	DeletedAt                  types.String `tfsdk:"deleted_at"`
	LastUsedAt                 types.String `tfsdk:"last_used_at"`
	IdentityBindings           types.Set    `tfsdk:"identity_bindings"`
	LatestVersion              types.Int64  `tfsdk:"latest_version"`
	AccessAllSubagents         types.Bool   `tfsdk:"access_all_subagents"`
	AccessAllTools             types.Bool   `tfsdk:"access_all_tools"`
	ProgressiveSubagentLoading types.Bool   `tfsdk:"progressive_subagent_loading"`
	MissingCredentialBehavior  types.String `tfsdk:"missing_credential_behavior"`
	EnvironmentId              types.String `tfsdk:"environment_id"`

	ID                 types.String      `tfsdk:"id"`
	Name               types.String      `tfsdk:"name"`
	Description        types.String      `tfsdk:"description"`
	Icon               types.String      `tfsdk:"icon"`
	KnowledgeBaseIds   types.List        `tfsdk:"knowledge_base_ids"`
	ConnectorIds       types.List        `tfsdk:"connector_ids"`
	PassthroughHeaders types.List        `tfsdk:"passthrough_headers"`
	IdentityProviderId types.String      `tfsdk:"identity_provider_id"`
	ToolExposureMode   types.String      `tfsdk:"tool_exposure_mode"`
	IsDefault          types.Bool        `tfsdk:"is_default"`
	Labels             []AgentLabelModel `tfsdk:"labels"`
}

func (r *McpGatewayResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + r.resourceSuffix()
}

func (r *McpGatewayResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Version:             1,
		MarkdownDescription: "Unified MCP endpoint that aggregates installed tools and (optionally) knowledge sources, with optional inbound JWT auth via `identity_provider_id`.",
		Attributes: map[string]schema.Attribute{
			"permissions":          initialGrantsAttribute(),
			"access_all_subagents": schema.BoolAttribute{Optional: true, Computed: true, MarkdownDescription: "Whether callers can delegate to any accessible internal agent, subject to subagent exclusions."},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "MCP gateway identifier",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name":        schema.StringAttribute{Required: true, MarkdownDescription: "Gateway name"},
			"description": schema.StringAttribute{Optional: true, MarkdownDescription: "Human-readable description"},
			"icon":        schema.StringAttribute{Optional: true, MarkdownDescription: "Emoji or base64 image data URL"},
			"knowledge_base_ids": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Knowledge base IDs the gateway has access to",
			},
			"connector_ids": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Knowledge connector IDs the gateway has access to",
			},
			"passthrough_headers": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Allowlist of HTTP header names to forward from gateway requests to downstream MCP servers",
			},
			"identity_provider_id": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Identity provider used to validate inbound JWTs. Reference an `archestra_identity_provider`. Omit to disable JWT auth.",
			},
			"tool_exposure_mode": schema.StringAttribute{
				Optional:   true,
				Computed:   true,
				Validators: []validator.String{stringvalidator.OneOf("full", "search_and_run_only")},
				MarkdownDescription: "How assigned tools are exposed to clients. `full` lists every assigned tool; " +
					"`search_and_run_only` (progressive tool loading) lists only `search_tools` and `run_tool` and " +
					"resolves the rest on demand, which keeps a large tool set out of the client's context window.",
			},
			"is_default": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether this is the default MCP gateway",
			},
			"labels": schema.SetNestedAttribute{
				Optional:            true,
				MarkdownDescription: "Key/value labels for organizing gateways",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"key":   schema.StringAttribute{Required: true},
						"value": schema.StringAttribute{Required: true},
					},
				},
			},
		},
	}
	for name, attribute := range gatewayRelationshipAttributes() {
		resp.Schema.Attributes[name] = attribute
	}
	for name, attribute := range currentGatewayAttributes() {
		resp.Schema.Attributes[name] = attribute
	}
	resp.Schema.Attributes["subagent_load_balancing"] = subagentLoadBalancingAttribute("gateway")
	if r.apiAgentType() == "profile" {
		resp.Schema.MarkdownDescription = "External LLM API gateway profile for tool routing, policy enforcement and inbound identity; the platform-owned LLM Proxy singleton is managed by Archestra."
	}

}

func (r *McpGatewayResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.ClientWithResponses)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.ClientWithResponses, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	r.client = c
}

func (r *McpGatewayResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	defer finishParentCreate(ctx, r.client, "mcpGateway", "id", resp)

	priorNull := tftypes.NewValue(req.Plan.Schema.Type().TerraformType(ctx), nil)
	patch := MergePatch(ctx, req.Plan.Raw, priorNull, mcpGatewayAttrSpec, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	patch["agentType"] = r.apiAgentType()
	// The platform accepts GitHub Actions access only on an existing gateway.
	githubAccess, hasGithubAccess := patch["githubActionsAccess"]
	delete(patch, "githubActionsAccess")
	LogPatch(ctx, "archestra_"+r.resourceSuffix()+" Create", patch, mcpGatewayAttrSpec)

	body, err := json.Marshal(patch)
	if err != nil {
		resp.Diagnostics.AddError("Marshal Error", fmt.Sprintf("unable to marshal merge patch: %s", err))
		return
	}

	apiResp, err := r.client.CreateAgentWithBodyWithResponse(ctx, "application/json", bytes.NewReader(body))
	if err != nil {
		resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to create MCP gateway: %s", err))
		return
	}
	if apiResp.JSON200 == nil {
		resp.Diagnostics.AddError(
			"Unexpected API Response",
			fmt.Sprintf("Expected 200 OK, got status %d: %s", apiResp.StatusCode(), string(apiResp.Body)),
		)
		return
	}

	var data McpGatewayResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.flatten(ctx, &data, apiResp.Body, &resp.Diagnostics)
	resolveInitialGrants(&data.InitialGrants)
	partial := data
	nullUnknownGatewayRelationships(&partial)
	resp.Diagnostics.Append(resp.State.Set(ctx, &partial)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if hasGithubAccess {
		r.writeGithubActionsAccess(ctx, &data, githubAccess, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	r.writeRelationships(ctx, &data, &McpGatewayResourceModel{}, req.Config, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	r.refreshMetadataAfterWrite(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	r.readRelationships(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resolveInitialGrants(&data.InitialGrants)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *McpGatewayResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data McpGatewayResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if data.ID.IsNull() || data.ID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	id, err := uuid.Parse(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", fmt.Sprintf("Unable to parse MCP gateway ID: %s", err))
		return
	}

	apiResp, err := r.client.GetAgentWithResponse(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to read MCP gateway, got error: %s", err))
		return
	}
	if apiResp.JSON404 != nil {
		resp.State.RemoveResource(ctx)
		return
	}
	if apiResp.JSON200 == nil {
		resp.Diagnostics.AddError(
			"Unexpected API Response",
			fmt.Sprintf("Expected 200 OK, got status %d", apiResp.StatusCode()),
		)
		return
	}

	r.flatten(ctx, &data, apiResp.Body, &resp.Diagnostics)
	r.readRelationships(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resolveInitialGrants(&data.InitialGrants)
	readParentPermissions(ctx, r.client, "mcpGateway", data.ID.ValueString(), &data.InitialGrants, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *McpGatewayResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	finishPermissions := beginParentPermissionUpdate(ctx, r.client, "mcpGateway", "id", req, resp)
	if resp.Diagnostics.HasError() {
		return
	}
	defer finishPermissions()

	var stateData McpGatewayResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &stateData)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := uuid.Parse(stateData.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", fmt.Sprintf("Unable to parse MCP gateway ID: %s", err))
		return
	}

	patch := MergePatch(ctx, req.Plan.Raw, req.State.Raw, mcpGatewayAttrSpec, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	LogPatch(ctx, "archestra_"+r.resourceSuffix()+" Update", patch, mcpGatewayAttrSpec)

	body, err := json.Marshal(patch)
	if err != nil {
		resp.Diagnostics.AddError("Marshal Error", fmt.Sprintf("unable to marshal merge patch: %s", err))
		return
	}

	apiResp, err := r.client.UpdateAgentWithBodyWithResponse(ctx, id, "application/json", bytes.NewReader(body))
	if err != nil {
		resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to update MCP gateway: %s", err))
		return
	}
	if IsNotFound(apiResp) {
		resp.Diagnostics.AddError(
			"Resource Deleted Outside Terraform",
			"The resource was deleted on the backend between refresh and apply. "+
				"Re-run `terraform apply` — the next refresh drops it from state and the plan recreates it.",
		)
		return
	}
	if apiResp.JSON200 == nil {
		resp.Diagnostics.AddError(
			"Unexpected API Response",
			fmt.Sprintf("Expected 200 OK, got status %d: %s", apiResp.StatusCode(), string(apiResp.Body)),
		)
		return
	}

	var data McpGatewayResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.flatten(ctx, &data, apiResp.Body, &resp.Diagnostics)
	r.writeRelationships(ctx, &data, &stateData, req.Config, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	r.refreshMetadataAfterWrite(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	r.readRelationships(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resolveInitialGrants(&data.InitialGrants)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *McpGatewayResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data McpGatewayResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := uuid.Parse(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", fmt.Sprintf("Unable to parse MCP gateway ID: %s", err))
		return
	}

	apiResp, err := r.client.DeleteAgentWithResponse(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to delete MCP gateway, got error: %s", err))
		return
	}
	if apiResp.JSON200 == nil && apiResp.JSON404 == nil {
		resp.Diagnostics.AddError(
			"Unexpected API Response",
			fmt.Sprintf("Expected 200 OK or 404 Not Found, got status %d", apiResp.StatusCode()),
		)
	}
}

func (r *McpGatewayResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *McpGatewayResource) flatten(ctx context.Context, data *McpGatewayResourceModel, body []byte, diags *diag.Diagnostics) {
	resp := parseAgentResponse(body, diags)
	if resp == nil {
		return
	}

	flattenCurrentGatewayFields(data, body, diags)
	if diags.HasError() {
		return
	}
	data.SubagentLoadBalancing = subagentLoadBalancingFromResponse(body, data.SubagentLoadBalancing, diags)
	if resp.AgentType != "" && resp.AgentType != r.apiAgentType() {
		diags.AddError("Incorrect Agent Type", "The remote object is not the subtype managed by this resource.")
		return
	}
	data.AccessAllSubagents = types.BoolValue(resp.AccessAllSubagents)
	data.ID = types.StringValue(resp.Id.String())
	data.Name = types.StringValue(resp.Name)
	optionalStringFromAPI(&data.Description, resp.Description)
	optionalStringFromAPI(&data.Icon, resp.Icon)
	optionalStringFromAPI(&data.IdentityProviderId, resp.IdentityProviderId)

	stringListFromAPI(ctx, &data.KnowledgeBaseIds, resp.KnowledgeBaseIds, diags)
	stringListFromAPI(ctx, &data.ConnectorIds, resp.ConnectorIds, diags)

	if resp.PassthroughHeaders != nil {
		list, d := types.ListValueFrom(ctx, types.StringType, *resp.PassthroughHeaders)
		diags.Append(d...)
		data.PassthroughHeaders = list
	} else if !data.PassthroughHeaders.IsNull() {
		data.PassthroughHeaders = types.ListNull(types.StringType)
	}

	optionalStringFromAPI(&data.ToolExposureMode, resp.ToolExposureMode)
	data.IsDefault = types.BoolValue(resp.IsDefault)

	data.Labels = flattenAgentLabels(data.Labels, resp.Labels)
}

// AttrSpecs implements resourceWithAttrSpec — activates the schema↔AttrSpec
// drift lint for this resource.
func (r *McpGatewayResource) AttrSpecs() []AttrSpec { return mcpGatewayAttrSpec }

func (r *McpGatewayResource) APIShape() any { return client.GetAgentResponse{} }

// KnownIntentionallySkipped — wire fields not modeled on archestra_mcp_gateway.
// Same agent-table discriminator + audit-field situation as archestra_agent.
// Fields excluded here belong to archestra_agent (system_prompt,
// built_in_agent_config, llm config, incoming email, suggested prompts) or
// aren't relevant to a gateway (isDefault, scope, teams). slug + tools follow the same convention as
// the other agent-table resources.
func (r *McpGatewayResource) KnownIntentionallySkipped() []string {
	// Legacy visibility/skill projections and secret-storage pointers are not managed.
	// Gateway records share an agent response, but do not run agent runtimes or inference.
	return []string{
		"accessAllSkills", "isPersonalGateway", "isPersonalProxy", "runtimeSecretId", "activationSkillMode", "activationSkillPolicyRevision", "activationSkillsCount", "llmProviderRequiresPerUserCredential", "modelId", "fastModelId", "smartModelId", "resolvedLlmModelName", "resolvedLlmProvider", "resolvedLlmProviderKeyName", "resolvedLlmPersonalSubscription", "runtime", "sandboxAvailable",
		"agentType", "authorId", "authorName", "builtIn", "organizationId",
		"createdAt", "updatedAt", "builtInAgentConfig", "suggestedPrompts",
		"systemPrompt", "llmModel", "llmApiKeyId", "isDefault", "scope",
		"teams", "incomingEmailEnabled",
		"incomingEmailAllowedDomain", "incomingEmailSecurityMode", "icon",
		"slug", "tools", "users",
		// Egress policy governs Agent Runtimes and Code Sandboxes; gateways run neither.
		"networkPolicy",
		// Where an agent's runs start; gateways start none.
		"runtimeNamespace", "runtimePlacement",
	}
}

// mcpGatewayAttrSpec declares the wire shape for `archestra_mcp_gateway`. Same
// underlying agents table as archestra_agent. No JSONB
// sub-objects — top-level columns only — but several Postgres `text[]`
// columns (knowledge_base_ids, connector_ids, passthrough_headers) which are
// atomic on the wire (Kind: List).
var mcpGatewayAttrSpec = append(gatewayRelationshipAttrSpecs(), []AttrSpec{
	githubActionsAccessAttrSpec,
	subagentLoadBalancingAttrSpec,
	initialGrantsAttrSpec,
	{TFName: "access_all_subagents", JSONName: "accessAllSubagents", Kind: Scalar, OmitOnNull: true},
	{TFName: "access_all_tools", JSONName: "accessAllTools", Kind: Scalar, OmitOnNull: true},
	{TFName: "progressive_subagent_loading", JSONName: "progressiveSubagentLoading", Kind: Scalar, OmitOnNull: true},
	{TFName: "missing_credential_behavior", JSONName: "missingCredentialBehavior", Kind: Scalar, OmitOnNull: true},
	{TFName: "environment_id", JSONName: "environmentId", Kind: Scalar, OmitOnNull: false},

	{TFName: "name", JSONName: "name", Kind: Scalar},
	{TFName: "description", JSONName: "description", Kind: Scalar},
	{TFName: "icon", JSONName: "icon", Kind: Scalar},
	{TFName: "knowledge_base_ids", JSONName: "knowledgeBaseIds", Kind: List},
	{TFName: "connector_ids", JSONName: "connectorIds", Kind: List},
	{TFName: "passthrough_headers", JSONName: "passthroughHeaders", Kind: List},
	{TFName: "identity_provider_id", JSONName: "identityProviderId", Kind: Scalar},
	{TFName: "tool_exposure_mode", JSONName: "toolExposureMode", Kind: Scalar},
	{TFName: "is_default", JSONName: "isDefault", Kind: Scalar},
	{
		TFName: "labels", JSONName: "labels", Kind: Set,
		Children: []AttrSpec{
			{TFName: "key", JSONName: "key", Kind: Scalar},
			{TFName: "value", JSONName: "value", Kind: Scalar},
		},
	},
}...)

func (r *McpGatewayResource) refreshMetadataAfterWrite(ctx context.Context, data *McpGatewayResourceModel, diags *diag.Diagnostics) {
	identifier, err := uuid.Parse(data.ID.ValueString())
	if err != nil {
		diags.AddError("Invalid Created Identifier", "The API did not return a valid agent ID.")
		return
	}
	response, err := r.client.GetAgentWithResponse(ctx, identifier)
	if err != nil {
		diags.AddError("Agent Refresh Failed", "The object was written but its full metadata could not be read. Refresh state before retrying.")
		return
	}
	if response.JSON200 == nil {
		diags.AddError("Agent Refresh Failed", fmt.Sprintf("The object was written but metadata read returned %d. Refresh state before retrying.", response.StatusCode()))
		return
	}
	r.flatten(ctx, data, response.Body, diags)
}
