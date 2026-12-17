package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var _ resource.Resource = &LlmModelResource{}
var _ resource.ResourceWithImportState = &LlmModelResource{}

func NewLlmModelResource() resource.Resource {
	return &LlmModelResource{}
}

type LlmModelResource struct {
	client *client.ClientWithResponses
}

type LlmModelResourceModel struct {
	LongContextThreshold                 types.Int64          `tfsdk:"long_context_threshold"`
	LongContextPricePerMillionInput      types.String         `tfsdk:"long_context_price_per_million_input"`
	LongContextPricePerMillionOutput     types.String         `tfsdk:"long_context_price_per_million_output"`
	LongContextPricePerMillionCacheRead  types.String         `tfsdk:"long_context_price_per_million_cache_read"`
	LongContextPricePerMillionCacheWrite types.String         `tfsdk:"long_context_price_per_million_cache_write"`
	MediaPricing                         jsontypes.Normalized `tfsdk:"media_pricing"`
	InitialGrants                        types.Set            `tfsdk:"permissions"`
	EmbeddingDimensions                  types.Int64          `tfsdk:"embedding_dimensions"`
	EffectiveEmbeddingDimensions         types.Int64          `tfsdk:"effective_embedding_dimensions"`
	EffectiveInputModalities             types.List           `tfsdk:"effective_input_modalities"`
	EffectiveOutputModalities            types.List           `tfsdk:"effective_output_modalities"`
	CustomPricePerMillionCacheRead       types.String         `tfsdk:"custom_price_per_million_cache_read"`
	CustomPricePerMillionCacheWrite      types.String         `tfsdk:"custom_price_per_million_cache_write"`
	CachePriceSource                     types.String         `tfsdk:"cache_price_source"`
	CacheReadPricePerToken               types.String         `tfsdk:"cache_read_price_per_token"`
	CacheWritePricePerToken              types.String         `tfsdk:"cache_write_price_per_token"`
	PricePerMillionCacheRead             types.String         `tfsdk:"price_per_million_cache_read"`
	PricePerMillionCacheWrite            types.String         `tfsdk:"price_per_million_cache_write"`
	CustomContextLength                  types.Int64          `tfsdk:"custom_context_length"`
	CustomOutputLength                   types.Int64          `tfsdk:"custom_output_length"`
	OutputLength                         types.Int64          `tfsdk:"output_length"`
	EmbeddingClientImageCapable          types.Bool           `tfsdk:"embedding_client_image_capable"`
	IsFree                               types.Bool           `tfsdk:"is_free"`
	SupportsReasoningEffort              types.Bool           `tfsdk:"supports_reasoning_effort"`
	ConfiguredParameters                 jsontypes.Normalized `tfsdk:"configured_parameters"`
	DefaultParameters                    jsontypes.Normalized `tfsdk:"default_parameters"`
	Teams                                jsontypes.Normalized `tfsdk:"teams"`
	Users                                jsontypes.Normalized `tfsdk:"users"`
	EffectiveContextLength               types.Float64        `tfsdk:"effective_context_length"`
	SupportedEndpoints                   types.List           `tfsdk:"supported_endpoints"`
	SupportedReasoningEfforts            types.List           `tfsdk:"supported_reasoning_efforts"`
	DefaultReasoningEffortLevels         types.List           `tfsdk:"default_reasoning_effort_levels"`
	Labels                               []AgentLabelModel    `tfsdk:"labels"`

	ID                          types.String `tfsdk:"id"`
	ModelID                     types.String `tfsdk:"model_id"`
	Provider                    types.String `tfsdk:"llm_provider"`
	Description                 types.String `tfsdk:"description"`
	ContextLength               types.Int64  `tfsdk:"context_length"`
	CustomPricePerMillionInput  types.String `tfsdk:"custom_price_per_million_input"`
	CustomPricePerMillionOutput types.String `tfsdk:"custom_price_per_million_output"`
	Ignored                     types.Bool   `tfsdk:"ignored"`
	InputModalities             types.List   `tfsdk:"input_modalities"`
	OutputModalities            types.List   `tfsdk:"output_modalities"`
	PricePerMillionInput        types.String `tfsdk:"price_per_million_input"`
	PricePerMillionOutput       types.String `tfsdk:"price_per_million_output"`
	IsCustomPrice               types.Bool   `tfsdk:"is_custom_price"`
	PriceSource                 types.String `tfsdk:"price_source"`
}

func (r *LlmModelResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_model"
}

func (r *LlmModelResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Version:             1,
		MarkdownDescription: "Pricing and settings override for an LLM model auto-discovered from an `archestra_model_provider`. Adopt-only — `terraform destroy` reverts the override; the model itself is never deleted, and existing sharing is preserved.",

		Attributes: map[string]schema.Attribute{
			"permissions": nonAtomicPermissionsAttribute(),
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Model UUID (internal identifier)",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"model_id": schema.StringAttribute{
				MarkdownDescription: "The model identifier (e.g., `gpt-4o`, `claude-sonnet-4-20250514`). Must match a model the platform has discovered via a configured `archestra_model_provider` — the backend rejects IDs that aren't in any provider's discovered model list. Check the UI's model picker for the live set.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"llm_provider": schema.StringAttribute{
				MarkdownDescription: "LLM provider used to disambiguate model names shared by multiple providers.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Model description",
				Computed:            true,
			},
			"context_length": schema.Int64Attribute{
				MarkdownDescription: "Maximum context length in tokens",
				Computed:            true,
			},
			"custom_price_per_million_input": schema.StringAttribute{
				MarkdownDescription: "Custom price per million input tokens (overrides provider pricing)",
				Optional:            true,
			},
			"custom_price_per_million_output": schema.StringAttribute{
				MarkdownDescription: "Custom price per million output tokens (overrides provider pricing)",
				Optional:            true,
			},
			"ignored": schema.BoolAttribute{
				MarkdownDescription: "Whether the model is ignored (hidden from model selection)",
				Optional:            true,
				Computed:            true,
			},
			"input_modalities": schema.ListAttribute{
				MarkdownDescription: "Input modality overrides. Valid values: `text`, `image`, `audio`, `video`, `pdf`. Removing from configuration sets the column to null on the next apply; subsequent provider sync may repopulate it from `models.dev` capabilities.",
				Optional:            true,
				ElementType:         types.StringType,
			},
			"output_modalities": schema.ListAttribute{
				MarkdownDescription: "Output modality overrides. Valid values: `text`, `image`, `audio`, `decisions` (a decision model for auto routing). Removing from configuration sets the column to null on the next apply; subsequent provider sync may repopulate it from `models.dev` capabilities.",
				Optional:            true,
				ElementType:         types.StringType,
			},
			"price_per_million_input": schema.StringAttribute{
				MarkdownDescription: "Effective price per million input tokens (computed from custom or provider pricing)",
				Computed:            true,
			},
			"price_per_million_output": schema.StringAttribute{
				MarkdownDescription: "Effective price per million output tokens (computed from custom or provider pricing)",
				Computed:            true,
			},
			"is_custom_price": schema.BoolAttribute{
				MarkdownDescription: "Whether custom pricing is active",
				Computed:            true,
			},
			"price_source": schema.StringAttribute{
				MarkdownDescription: "Source of the current pricing: `custom`, `models_dev`, or `default`",
				Computed:            true,
			},
		},
	}
	for name, attribute := range currentModelAttributes() {
		resp.Schema.Attributes[name] = attribute
	}

}

func (r *LlmModelResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.ClientWithResponses)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.ClientWithResponses, got: %T", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *LlmModelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	defer finishParentCreate(ctx, r.client, "llmModel", "id", resp)

	var data LlmModelResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Look up the model by model_id from the list of all models
	modelsResp, err := r.client.GetModelsWithApiKeysWithResponse(ctx, nil)
	if err != nil {
		resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to list models: %s", err))
		return
	}

	if modelsResp.JSON200 == nil {
		resp.Diagnostics.AddError("Unexpected API Response", fmt.Sprintf("Expected 200 OK, got status %d", modelsResp.StatusCode()))
		return
	}

	targetModelID := data.ModelID.ValueString()
	var foundID *uuid.UUID

	for _, model := range *modelsResp.JSON200 {
		if model.ModelId == targetModelID && (data.Provider.IsNull() || data.Provider.IsUnknown() || data.Provider.ValueString() == string(model.Provider)) {
			if foundID != nil {
				resp.Diagnostics.AddError("Ambiguous Model Name", "Multiple providers expose this model_id. Set llm_provider to select the intended provider.")
				return
			}
			id := model.Id
			foundID = &id
		}
	}

	if foundID == nil {
		resp.Diagnostics.AddError(
			"Model Not Found",
			fmt.Sprintf("Model '%s' not found. Models are discovered from configured LLM provider API keys. Ensure the provider has been synced.", targetModelID),
		)
		return
	}

	data.ID = types.StringValue(foundID.String())

	prior := tftypes.NewValue(req.Plan.Raw.Type(), nil)
	patch := MergePatch(ctx, req.Plan.Raw, prior, llmModelAttrSpec, &resp.Diagnostics)
	completeLongContextPatch(&data, patch)
	if resp.Diagnostics.HasError() {
		return
	}
	if len(patch) > 0 {
		LogPatch(ctx, "archestra_model Create", patch, llmModelAttrSpec)
		bodyBytes, err := json.Marshal(patch)
		if err != nil {
			resp.Diagnostics.AddError("Marshal Error", fmt.Sprintf("Unable to marshal request body: %s", err))
			return
		}
		updateResp, err := r.client.UpdateModelWithBodyWithResponse(ctx, *foundID, "application/json", bytes.NewReader(bodyBytes))
		if err != nil {
			resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to update model pricing: %s", err))
			return
		}
		if IsNotFound(updateResp) {
			resp.State.RemoveResource(ctx)
			return
		}
		if updateResp.JSON200 == nil {
			resp.Diagnostics.AddError("Unexpected API Response", fmt.Sprintf("Expected 200 OK, got status %d: %s", updateResp.StatusCode(), string(updateResp.Body)))
			return
		}
	}

	// Read back full state
	r.readModelState(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resolveInitialGrants(&data.InitialGrants)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *LlmModelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data LlmModelResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if data.ID.IsNull() || data.ID.IsUnknown() || data.ID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	r.readModelState(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	readParentPermissions(ctx, r.client, "llmModel", data.ID.ValueString(), &data.InitialGrants, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *LlmModelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	finishPermissions := beginParentPermissionUpdate(ctx, r.client, "llmModel", "id", req, resp)
	if resp.Diagnostics.HasError() {
		return
	}
	defer finishPermissions()

	var data LlmModelResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := uuid.Parse(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", fmt.Sprintf("Unable to parse model ID: %s", err))
		return
	}

	patch := MergePatch(ctx, req.Plan.Raw, req.State.Raw, llmModelAttrSpec, &resp.Diagnostics)
	completeLongContextPatch(&data, patch)
	if resp.Diagnostics.HasError() {
		return
	}
	if len(patch) == 0 {
		resp.State = req.State
		return
	}
	LogPatch(ctx, "archestra_model Update", patch, llmModelAttrSpec)

	bodyBytes, err := json.Marshal(patch)
	if err != nil {
		resp.Diagnostics.AddError("Marshal Error", fmt.Sprintf("Unable to marshal request body: %s", err))
		return
	}
	updateResp, err := r.client.UpdateModelWithBodyWithResponse(ctx, id, "application/json", bytes.NewReader(bodyBytes))
	if err != nil {
		resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to update model: %s", err))
		return
	}
	if IsNotFound(updateResp) {
		resp.Diagnostics.AddError(
			"Resource Deleted Outside Terraform",
			"The resource was deleted on the backend between refresh and apply. "+
				"Re-run `terraform apply` — the next refresh drops it from state and the plan recreates it.",
		)
		return
	}

	if updateResp.JSON200 == nil {
		resp.Diagnostics.AddError("Unexpected API Response", fmt.Sprintf("Expected 200 OK, got status %d: %s", updateResp.StatusCode(), string(updateResp.Body)))
		return
	}

	r.readModelState(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *LlmModelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Models cannot be deleted — they are discovered from LLM providers.
	// Removing from Terraform state only.

	var data LlmModelResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Clear custom pricing on destroy so the model reverts to provider defaults
	id, err := uuid.Parse(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid Model ID", err.Error())
		return
	}
	patch := map[string]any{
		"customPricePerMillionInput": nil, "customPricePerMillionOutput": nil,
		"customPricePerMillionCacheRead": nil, "customPricePerMillionCacheWrite": nil,
		"customContextLength": nil, "customOutputLength": nil, "ignored": false,
	}
	if !data.LongContextThreshold.IsNull() {
		patch["longContextThreshold"] = nil
		patch["longContextPricePerMillionInput"] = nil
		patch["longContextPricePerMillionOutput"] = nil
		patch["longContextPricePerMillionCacheRead"] = nil
		patch["longContextPricePerMillionCacheWrite"] = nil
	}
	if !data.ConfiguredParameters.IsNull() {
		patch["configuredParameters"] = nil
	}
	if !data.InputModalities.IsNull() {
		patch["inputModalities"] = nil
	}
	if !data.EmbeddingDimensions.IsNull() {
		patch["embeddingDimensions"] = nil
	}
	if !data.OutputModalities.IsNull() {
		patch["outputModalities"] = nil
	}
	if data.Labels != nil {
		patch["labels"] = []any{}
	}
	body, err := json.Marshal(patch)
	if err != nil {
		resp.Diagnostics.AddError("Model Reset Failed", err.Error())
		return
	}
	result, err := r.client.UpdateModelWithBodyWithResponse(ctx, id, "application/json", bytes.NewReader(body))
	if err != nil {
		resp.Diagnostics.AddError("Model Reset Failed", err.Error())
		return
	}
	if result.JSON200 == nil && !IsNotFound(result) {
		resp.Diagnostics.AddError("Model Reset Failed", fmt.Sprintf("Expected 200 or 404 while clearing model overrides, got %d.", result.StatusCode()))
	}

}

func (r *LlmModelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// UUID imports are unambiguous; a bare model name is accepted only when unique.
	modelID := req.ID

	modelsResp, err := r.client.GetModelsWithApiKeysWithResponse(ctx, nil)
	if err != nil {
		resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to list models: %s", err))
		return
	}

	if modelsResp.JSON200 == nil {
		resp.Diagnostics.AddError("Unexpected API Response", fmt.Sprintf("Expected 200 OK, got status %d", modelsResp.StatusCode()))
		return
	}

	var matchedID, matchedModelID string
	for _, model := range *modelsResp.JSON200 {
		if model.Id.String() == modelID {
			matchedID = model.Id.String()
			matchedModelID = model.ModelId
			break
		}
		if model.ModelId == modelID {
			if matchedID != "" {
				resp.Diagnostics.AddError("Ambiguous Model Name", "Multiple providers expose this model name. Import using the intended model UUID.")
				return
			}
			matchedID = model.Id.String()
			matchedModelID = model.ModelId
		}
	}
	if matchedID != "" {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), matchedID)...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("model_id"), matchedModelID)...)
		return
	}

	resp.Diagnostics.AddError("Model Not Found", fmt.Sprintf("Model '%s' not found", modelID))
}

func (r *LlmModelResource) readModelState(ctx context.Context, data *LlmModelResourceModel, diags *diag.Diagnostics) {
	modelsResp, err := r.client.GetModelsWithApiKeysWithResponse(ctx, nil)
	if err != nil {
		diags.AddError("API Error", fmt.Sprintf("Unable to read models: %s", err))
		return
	}

	if modelsResp.JSON200 == nil {
		diags.AddError("Unexpected API Response", fmt.Sprintf("Expected 200 OK, got status %d", modelsResp.StatusCode()))
		return
	}

	targetID := data.ID.ValueString()

	for _, model := range *modelsResp.JSON200 {
		if model.Id.String() == targetID {
			flattenCurrentModelFields(ctx, data, model, diags)
			data.ModelID = types.StringValue(model.ModelId)
			data.Provider = types.StringValue(string(model.Provider))
			data.Ignored = types.BoolValue(model.Ignored)
			data.IsCustomPrice = types.BoolValue(model.IsCustomPrice)
			data.PriceSource = types.StringValue(string(model.PriceSource))

			if model.Description != nil {
				data.Description = types.StringValue(*model.Description)
			} else {
				data.Description = types.StringNull()
			}

			if model.ContextLength != nil {
				data.ContextLength = types.Int64Value(int64(*model.ContextLength))
			} else {
				data.ContextLength = types.Int64Null()
			}

			if model.InputModalities != nil && !data.InputModalities.IsNull() {
				vals := make([]string, len(*model.InputModalities))
				for i, v := range *model.InputModalities {
					vals[i] = string(v)
				}
				listVal, diag := types.ListValueFrom(ctx, types.StringType, vals)
				diags.Append(diag...)
				data.InputModalities = listVal
			} else {
				data.InputModalities = types.ListNull(types.StringType)
			}

			if model.OutputModalities != nil && !data.OutputModalities.IsNull() {
				vals := make([]string, len(*model.OutputModalities))
				for i, v := range *model.OutputModalities {
					vals[i] = string(v)
				}
				listVal, diag := types.ListValueFrom(ctx, types.StringType, vals)
				diags.Append(diag...)
				data.OutputModalities = listVal
			} else {
				data.OutputModalities = types.ListNull(types.StringType)
			}

			data.CustomPricePerMillionInput = modelPriceFromAPI(data.CustomPricePerMillionInput, model.CustomPricePerMillionInput)

			data.CustomPricePerMillionOutput = modelPriceFromAPI(data.CustomPricePerMillionOutput, model.CustomPricePerMillionOutput)

			if model.PricePerMillionInput != nil {
				data.PricePerMillionInput = types.StringValue(*model.PricePerMillionInput)
			} else {
				data.PricePerMillionInput = types.StringNull()
			}

			if model.PricePerMillionOutput != nil {
				data.PricePerMillionOutput = types.StringValue(*model.PricePerMillionOutput)
			} else {
				data.PricePerMillionOutput = types.StringNull()
			}

			return
		}
	}

	diags.AddError("Model Not Found", fmt.Sprintf("Model with ID %s no longer exists", targetID))
}
