package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var _ resource.Resource = &LLMProviderApiKeyResource{}
var _ resource.ResourceWithImportState = &LLMProviderApiKeyResource{}

func NewLLMProviderApiKeyResource() resource.Resource {
	return &LLMProviderApiKeyResource{}
}

type LLMProviderApiKeyResource struct {
	client *client.ClientWithResponses
}

type LLMProviderApiKeyResourceModel struct {
	IsGithubAppKey     types.Bool   `tfsdk:"is_github_app_key"`
	GithubOrganization types.String `tfsdk:"github_organization"`
	InitialGrants      types.Set    `tfsdk:"permissions"`
	AWSAccessKeyID     types.String `tfsdk:"aws_access_key_id"`
	AWSSecretAccessKey types.String `tfsdk:"aws_secret_access_key"`
	AWSSessionToken    types.String `tfsdk:"aws_session_token"`
	// Write-only: only in the configuration, never in plan or state.
	ApiKeyWO                  types.String      `tfsdk:"api_key_wo"`
	AWSAccessKeyIDWO          types.String      `tfsdk:"aws_access_key_id_wo"`
	AWSSecretAccessKeyWO      types.String      `tfsdk:"aws_secret_access_key_wo"`
	AWSSessionTokenWO         types.String      `tfsdk:"aws_session_token_wo"`
	ExtraHeadersWO            types.Map         `tfsdk:"extra_headers_wo"`
	SecretsWOVer              types.String      `tfsdk:"secrets_wo_version"`
	Shared                    types.Bool        `tfsdk:"shared"`
	ExtraHeaders              types.Map         `tfsdk:"extra_headers"`
	InferenceBaseURL          types.String      `tfsdk:"inference_base_url"`
	AzureIdentity             types.Object      `tfsdk:"azure_identity"`
	VertexAiSettings          types.Object      `tfsdk:"vertex_ai_settings"`
	Labels                    []AgentLabelModel `tfsdk:"labels"`
	CreatedBy                 types.String      `tfsdk:"created_by"`
	CreatedByServiceAccountID types.String      `tfsdk:"created_by_service_account_id"`
	RequiresReauthentication  types.Bool        `tfsdk:"requires_reauthentication"`
	SubscriptionKind          types.String      `tfsdk:"subscription_kind"`
	Plan                      types.String      `tfsdk:"plan"`
	IsAgentKey                types.Bool        `tfsdk:"is_agent_key"`
	ID                        types.String      `tfsdk:"id"`
	Name                      types.String      `tfsdk:"name"`
	ApiKey                    types.String      `tfsdk:"api_key"`
	LLMProvider               types.String      `tfsdk:"llm_provider"`
	IsPrimary                 types.Bool        `tfsdk:"is_primary"`
	BaseUrl                   types.String      `tfsdk:"base_url"`
	Scope                     types.String      `tfsdk:"scope"`
	TeamID                    types.String      `tfsdk:"team_id"`
}

func (r *LLMProviderApiKeyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_model_provider"
}

func (r *LLMProviderApiKeyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Version:             2,
		MarkdownDescription: "API key for an LLM provider (OpenAI, Anthropic, etc.). Models are auto-discovered after creation. To keep the API key, AWS credentials and extra headers out of plan and state, set them with the `_wo` attributes and `secrets_wo_version`, for example from an ephemeral resource.",

		Attributes: map[string]schema.Attribute{
			"is_github_app_key":        schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether this credential is backed by a GitHub App."},
			"github_organization":      schema.StringAttribute{Computed: true, MarkdownDescription: "GitHub organization associated with this provider credential."},
			"permissions":              initialGrantsAttribute(),
			"aws_access_key_id":        sigV4Attribute("AWS access key identifier for Bedrock SigV4 authentication.", "aws_secret_access_key"),
			"aws_secret_access_key":    sigV4Attribute("AWS secret access key for Bedrock SigV4 authentication.", "aws_access_key_id"),
			"aws_session_token":        sigV4Attribute("Optional AWS session token for temporary Bedrock credentials.", "aws_access_key_id", "aws_secret_access_key"),
			"shared":                   schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown(), boolplanmodifier.RequiresReplace()}, MarkdownDescription: "Create an organization-owned provider key; ownership changes require replacement and omission preserves existing ownership."},
			"extra_headers":            schema.MapAttribute{Optional: true, Sensitive: true, ElementType: types.StringType, MarkdownDescription: "Additional HTTP headers sent to the provider endpoint."},
			"api_key_wo":               writeOnlyString("api_key", "secrets_wo_version", "key", "The API key value"),
			"aws_access_key_id_wo":     sigV4WriteOnlyAttribute("AWS access key identifier for Bedrock SigV4 authentication", "aws_access_key_id", "aws_secret_access_key_wo"),
			"aws_secret_access_key_wo": sigV4WriteOnlyAttribute("AWS secret access key for Bedrock SigV4 authentication", "aws_secret_access_key", "aws_access_key_id_wo"),
			"aws_session_token_wo":     sigV4WriteOnlyAttribute("Optional AWS session token for temporary Bedrock credentials", "aws_session_token", "aws_access_key_id_wo", "aws_secret_access_key_wo"),
			"extra_headers_wo": schema.MapAttribute{
				Optional: true, Sensitive: true, WriteOnly: true, ElementType: types.StringType,
				MarkdownDescription: "Additional HTTP headers sent to the provider endpoint, never stored in plan or state. Use it in place of `extra_headers`. Terraform sends them when the key is created and whenever `secrets_wo_version` changes.",
				Validators: []validator.Map{
					mapvalidator.ConflictsWith(path.MatchRoot("extra_headers")),
					mapvalidator.AlsoRequires(path.MatchRoot("secrets_wo_version")),
				},
			},
			"secrets_wo_version": writeOnlyVersion([]path.Expression{
				path.MatchRoot("api_key_wo"), path.MatchRoot("aws_access_key_id_wo"), path.MatchRoot("extra_headers_wo"),
			}, "key", "Becomes null when the key no longer holds its stored API key or AWS credentials, so the next apply sends them again.", false),
			"inference_base_url":            schema.StringAttribute{Optional: true, MarkdownDescription: "Runtime endpoint override, separate from the discovery base URL."},
			"azure_identity":                azureIdentitySchemaAttribute(),
			"vertex_ai_settings":            vertexAiSettingsSchemaAttribute(),
			"labels":                        schema.SetNestedAttribute{Optional: true, MarkdownDescription: "Labels assigned to the provider key.", NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{"key": schema.StringAttribute{Required: true}, "value": schema.StringAttribute{Required: true}}}},
			"created_by":                    schema.StringAttribute{Computed: true, MarkdownDescription: "Creator identity metadata as JSON."},
			"created_by_service_account_id": schema.StringAttribute{Computed: true, MarkdownDescription: "Service account that created the key."},
			"requires_reauthentication":     schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether the credential requires reauthentication."},
			"subscription_kind":             schema.StringAttribute{Computed: true, MarkdownDescription: "Subscription credential type, when applicable."},
			"plan":                          schema.StringAttribute{Computed: true, MarkdownDescription: "Provider plan the stored credential belongs to: `apiKey`, `personal` or `enterprise`."},
			"is_agent_key":                  schema.BoolAttribute{Computed: true, MarkdownDescription: "True for a platform-managed agent key, which rejects user edits."},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "LLM Provider API key identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the API key",
				Required:            true,
			},
			"api_key": schema.StringAttribute{
				MarkdownDescription: "The API key value.",
				Optional:            true,
				Sensitive:           true,
			},
			"llm_provider": schema.StringAttribute{
				MarkdownDescription: "LLM provider for this API key",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("anthropic", "archestra", "azure", "bedrock", "cerebras", "cohere", "deepseek", "gemini", "github-copilot", "groq", "jev", "kimi", "kimi-code", "microsoft-365-copilot", "minimax", "mistral", "ollama", "ollama-native", "openai", "openrouter", "perplexity", "vllm", "voyage", "xai", "zhipuai"),
				},
			},
			"is_primary": schema.BoolAttribute{
				MarkdownDescription: "Whether this API key is the primary key for the provider",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"base_url": schema.StringAttribute{
				MarkdownDescription: "Custom base URL for the LLM provider endpoint",
				Optional:            true,
			},
			"scope": schema.StringAttribute{
				MarkdownDescription: "Backend credential scope.",
				Computed:            true,
			},
			"team_id": schema.StringAttribute{
				MarkdownDescription: "Backend team association, when present.",
				Computed:            true,
			},
		},
	}
}

func (r *LLMProviderApiKeyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.ClientWithResponses)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.ClientWithResponses, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *LLMProviderApiKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	defer finishParentCreate(ctx, r.client, "llmProviderApiKey", "id", resp)

	var data LLMProviderApiKeyResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	prior := tftypes.NewValue(req.Plan.Raw.Type(), nil)
	patch := MergePatch(ctx, req.Plan.Raw, prior, llmProviderApiKeyAttrSpec, &resp.Diagnostics)
	sent := addModelProviderWriteOnly(ctx, patch, writeOnlyDue(data.SecretsWOVer, types.StringNull(), true), req.Config, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	setWriteOnlySent(ctx, resp.Private, sent, &resp.Diagnostics)
	LogPatch(ctx, "archestra_model_provider Create", patch, llmProviderApiKeyAttrSpec)

	bodyBytes, err := json.Marshal(patch)
	if err != nil {
		resp.Diagnostics.AddError("Marshal Error", fmt.Sprintf("Unable to marshal request body: %s", err))
		return
	}
	apiResp, err := r.client.CreateLlmProviderApiKeyWithBodyWithResponse(ctx, "application/json", bytes.NewReader(bodyBytes))
	if err != nil {
		resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to create LLM provider API key, got error: %s", err))
		return
	}

	if apiResp.JSON200 == nil {
		resp.Diagnostics.AddError(
			"Unexpected API Response",
			fmt.Sprintf("Expected 200 OK, got status %d: %s", apiResp.StatusCode(), string(apiResp.Body)),
		)
		return
	}

	data.ID = types.StringValue(apiResp.JSON200.Id.String())
	resolveInitialGrants(&data.InitialGrants)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.refreshKey(ctx, &data, &resp.Diagnostics)
	keepWriteOnlyHeadersOutOfState(&data, sent)
	resolveInitialGrants(&data.InitialGrants)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)

}

func (r *LLMProviderApiKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data LLMProviderApiKeyResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}
	if data.ID.IsNull() || data.ID.IsUnknown() || data.ID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	id, err := uuid.Parse(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", fmt.Sprintf("Unable to parse LLM provider API key ID: %s", err))
		return
	}

	apiResp, err := r.client.GetLlmProviderApiKeyWithResponse(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to read LLM provider API key, got error: %s", err))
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

	r.flattenKey(ctx, &data, apiResp, &resp.Diagnostics)
	sent := writeOnlySent(ctx, req.Private, &resp.Diagnostics)
	keepWriteOnlyHeadersOutOfState(&data, sent)
	// A key that lost the secret it was sent gets the write-only secrets
	// again on the next apply.
	for _, name := range sent {
		if name != "extra_headers_wo" && apiResp.JSON200.SecretId == nil {
			data.SecretsWOVer = types.StringNull()
		}
	}

	resolveInitialGrants(&data.InitialGrants)

	readParentPermissions(ctx, r.client, "llmProviderApiKey", data.ID.ValueString(), &data.InitialGrants, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *LLMProviderApiKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	finishPermissions := beginParentPermissionUpdate(ctx, r.client, "llmProviderApiKey", "id", req, resp)
	if resp.Diagnostics.HasError() {
		return
	}
	defer finishPermissions()

	var data LLMProviderApiKeyResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	id, err := uuid.Parse(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", fmt.Sprintf("Unable to parse LLM provider API key ID: %s", err))
		return
	}

	patch := MergePatch(ctx, req.Plan.Raw, req.State.Raw, llmProviderApiKeyAttrSpec, &resp.Diagnostics)
	var prior LLMProviderApiKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}
	prepareSigV4Patch(&data, &prior, patch)
	sent := writeOnlySent(ctx, req.Private, &resp.Diagnostics)
	if due := writeOnlyDue(data.SecretsWOVer, prior.SecretsWOVer, false); due {
		sent = addModelProviderWriteOnly(ctx, patch, due, req.Config, &resp.Diagnostics)
		setWriteOnlySent(ctx, resp.Private, sent, &resp.Diagnostics)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	if len(patch) == 0 {
		r.refreshKey(ctx, &data, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
		keepWriteOnlyHeadersOutOfState(&data, sent)
		resolveInitialGrants(&data.InitialGrants)
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}
	LogPatch(ctx, "archestra_model_provider Update", patch, llmProviderApiKeyAttrSpec)

	bodyBytes, err := json.Marshal(patch)
	if err != nil {
		resp.Diagnostics.AddError("Marshal Error", fmt.Sprintf("Unable to marshal request body: %s", err))
		return
	}
	apiResp, err := r.client.UpdateLlmProviderApiKeyWithBodyWithResponse(ctx, id, "application/json", bytes.NewReader(bodyBytes))
	if err != nil {
		resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to update LLM provider API key, got error: %s", err))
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

	r.refreshKey(ctx, &data, &resp.Diagnostics)
	keepWriteOnlyHeadersOutOfState(&data, sent)
	resolveInitialGrants(&data.InitialGrants)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)

}

// modelProviderWriteOnly maps each write-only secret to the API field it sets.
var modelProviderWriteOnly = []struct{ tfName, jsonName string }{
	{"api_key_wo", "apiKey"},
	{"aws_access_key_id_wo", "awsAccessKeyId"},
	{"aws_secret_access_key_wo", "awsSecretAccessKey"},
	{"aws_session_token_wo", "awsSessionToken"},
}

// addModelProviderWriteOnly adds the configured write-only secrets to the
// patch when due and returns the names of those it added.
func addModelProviderWriteOnly(ctx context.Context, patch map[string]any, due bool, config tfsdk.Config, diags *diag.Diagnostics) []string {
	if !due {
		return nil
	}
	var sent []string
	for _, secret := range modelProviderWriteOnly {
		if value, ok := configString(ctx, config, path.Root(secret.tfName), diags); ok {
			patch[secret.jsonName] = value
			sent = append(sent, secret.tfName)
		}
	}
	var headers types.Map
	diags.Append(config.GetAttribute(ctx, path.Root("extra_headers_wo"), &headers)...)
	if !headers.IsNull() && !headers.IsUnknown() {
		values := map[string]string{}
		diags.Append(headers.ElementsAs(ctx, &values, false)...)
		patch["extraHeaders"] = values
		sent = append(sent, "extra_headers_wo")
	}
	return sent
}

// keepWriteOnlyHeadersOutOfState drops the headers the API returns when they
// were set through extra_headers_wo.
func keepWriteOnlyHeadersOutOfState(data *LLMProviderApiKeyResourceModel, sent []string) {
	for _, name := range sent {
		if name == "extra_headers_wo" && !data.SecretsWOVer.IsNull() {
			data.ExtraHeaders = types.MapNull(types.StringType)
		}
	}
}

func (r *LLMProviderApiKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data LLMProviderApiKeyResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	id, err := uuid.Parse(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", fmt.Sprintf("Unable to parse LLM provider API key ID: %s", err))
		return
	}

	apiResp, err := r.client.DeleteLlmProviderApiKeyWithResponse(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to delete LLM provider API key, got error: %s", err))
		return
	}

	if apiResp.JSON200 == nil && apiResp.JSON404 == nil {
		resp.Diagnostics.AddError(
			"Unexpected API Response",
			fmt.Sprintf("Expected 200 OK or 404 Not Found, got status %d", apiResp.StatusCode()),
		)
		return
	}
}

func (r *LLMProviderApiKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
