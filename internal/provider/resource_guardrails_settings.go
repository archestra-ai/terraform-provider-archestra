package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = &GuardrailsSettingsResource{}

func NewGuardrailsSettingsResource() resource.Resource { return &GuardrailsSettingsResource{} }

// guardrailsSettingsID is the resource ID: the deployment has one set of
// guardrails settings and the API gives it no identifier.
const guardrailsSettingsID = "guardrails-settings"

// GuardrailsSettingsResource owns the model the guardrails annotator runs on.
// The settings always exist, so creating the resource adopts them and
// destroying it only stops managing them.
type GuardrailsSettingsResource struct{ client *client.ClientWithResponses }

type GuardrailsSettingsResourceModel struct {
	ID                   types.String `tfsdk:"id"`
	AnnotatorModelId     types.String `tfsdk:"annotator_model_id"`
	AnnotatorLlmApiKeyId types.String `tfsdk:"annotator_llm_api_key_id"`
}

var guardrailsSettingsAttrSpec = []AttrSpec{
	{TFName: "annotator_model_id", JSONName: "annotatorModelId", Kind: Scalar},
	{TFName: "annotator_llm_api_key_id", JSONName: "annotatorLlmApiKeyId", Kind: Scalar},
}

func (r *GuardrailsSettingsResource) AttrSpecs() []AttrSpec { return guardrailsSettingsAttrSpec }

func (r *GuardrailsSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_guardrails_settings"
}

func (r *GuardrailsSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The model that the guardrails annotator runs on. The settings always exist: creating this resource adopts them, and destroying it leaves them as they are.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Always `" + guardrailsSettingsID + "`."},
			"annotator_model_id": schema.StringAttribute{
				Optional:            true,
				Validators:          []validator.String{stringvalidator.AlsoRequires(path.MatchRoot("annotator_llm_api_key_id"))},
				MarkdownDescription: "Database UUID of the model the annotator uses, the `id` of an `archestra_model`; unset follows the organization's default. Set together with `annotator_llm_api_key_id`.",
			},
			"annotator_llm_api_key_id": schema.StringAttribute{
				Optional:            true,
				Validators:          []validator.String{stringvalidator.AlsoRequires(path.MatchRoot("annotator_model_id"))},
				MarkdownDescription: "ID of the provider key the annotator's model is reached through. Set together with `annotator_model_id`.",
			},
		},
	}
}

func (r *GuardrailsSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = resourceClient(req, resp)
}

func (r *GuardrailsSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data GuardrailsSettingsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, &data, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *GuardrailsSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data GuardrailsSettingsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Nothing adopted yet: Create adopts the settings.
	if data.ID.IsNull() || data.ID.IsUnknown() || data.ID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}
	result, err := r.client.GetGuardrailsDeploymentWithResponse(ctx)
	if err != nil {
		resp.Diagnostics.AddError("API Error", err.Error())
		return
	}
	if result.StatusCode() != 200 {
		resp.Diagnostics.AddError("Read Failed", fmt.Sprintf("API returned status %d: %s", result.StatusCode(), string(result.Body)))
		return
	}
	flattenGuardrailsSettings(&data, result.Body, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *GuardrailsSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data GuardrailsSettingsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, &data, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *GuardrailsSettingsResource) Delete(_ context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning("Guardrails settings left in place", "The guardrails settings always exist. Terraform stopped managing them; the annotator's model is unchanged.")
}

func (r *GuardrailsSettingsResource) ImportState(ctx context.Context, _ resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), guardrailsSettingsID)...)
}

// save sends the model and the key together on every change: the API checks
// them as a pair and reads one left out as cleared.
func (r *GuardrailsSettingsResource) save(ctx context.Context, data *GuardrailsSettingsResourceModel, diags *diag.Diagnostics) {
	body, err := json.Marshal(map[string]*string{
		"annotatorModelId":     data.AnnotatorModelId.ValueStringPointer(),
		"annotatorLlmApiKeyId": data.AnnotatorLlmApiKeyId.ValueStringPointer(),
	})
	if err != nil {
		diags.AddError("Request Error", err.Error())
		return
	}
	result, err := r.client.UpdateGuardrailsDeploymentWithBodyWithResponse(ctx, "application/json", bytes.NewReader(body))
	if err != nil {
		diags.AddError("API Error", err.Error())
		return
	}
	if result.StatusCode() != 200 {
		diags.AddError("Save Failed", fmt.Sprintf("API returned status %d: %s", result.StatusCode(), string(result.Body)))
		return
	}
	flattenGuardrailsSettings(data, result.Body, diags)
}

func flattenGuardrailsSettings(data *GuardrailsSettingsResourceModel, body []byte, diags *diag.Diagnostics) {
	var wire struct {
		AnnotatorModelId     *string `json:"annotatorModelId"`
		AnnotatorLlmApiKeyId *string `json:"annotatorLlmApiKeyId"`
	}
	if err := json.Unmarshal(body, &wire); err != nil {
		diags.AddError("Invalid API Response", err.Error())
		return
	}
	data.ID = types.StringValue(guardrailsSettingsID)
	data.AnnotatorModelId = types.StringPointerValue(wire.AnnotatorModelId)
	data.AnnotatorLlmApiKeyId = types.StringPointerValue(wire.AnnotatorLlmApiKeyId)
}
