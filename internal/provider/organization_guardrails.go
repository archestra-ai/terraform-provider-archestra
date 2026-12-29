package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// The guardrails settings live behind their own endpoint
// (/api/guardrails-deployment), not on the organization. Like the log archive,
// they are unmanaged until configured.
const guardrailsAttribute = "guardrails"

var guardrailsAttrTypes = map[string]attr.Type{
	"annotator_model_id":       types.StringType,
	"annotator_llm_api_key_id": types.StringType,
	"annotator_model_pool_id":  types.StringType,
}

func guardrailsSettingsAttribute() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		MarkdownDescription: "Guardrails settings. Omit to leave them unmanaged; `{}` returns the annotator to the organization's default model.",
		Attributes: map[string]schema.Attribute{
			"annotator_model_id": schema.StringAttribute{
				Optional:            true,
				Validators:          []validator.String{stringvalidator.AlsoRequires(path.MatchRelative().AtParent().AtName("annotator_llm_api_key_id"))},
				MarkdownDescription: "Database UUID of the model the guardrails annotator uses, the `id` of an `archestra_model`; unset follows the organization's default. Set together with `annotator_llm_api_key_id`.",
			},
			"annotator_llm_api_key_id": schema.StringAttribute{
				Optional:            true,
				Validators:          []validator.String{stringvalidator.AlsoRequires(path.MatchRelative().AtParent().AtName("annotator_model_id"))},
				MarkdownDescription: "ID of the provider key the annotator's model is reached through. Set together with `annotator_model_id`.",
			},
			"annotator_model_pool_id": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{stringvalidator.ConflictsWith(
					path.MatchRelative().AtParent().AtName("annotator_model_id"),
					path.MatchRelative().AtParent().AtName("annotator_llm_api_key_id"),
				)},
				MarkdownDescription: "ID of the `archestra_model_pool` the annotator's calls fail over across, instead of a model and key. The pool needs an enabled member on a shared provider key.",
			},
		},
	}
}

type guardrailsSettingsWire struct {
	AnnotatorModelId     *string `json:"annotatorModelId"`
	AnnotatorLlmApiKeyId *string `json:"annotatorLlmApiKeyId"`
	// Left out when unset: a model and key sent without it leave the pool, and
	// older releases refuse the unknown field.
	AnnotatorModelPoolId *string `json:"annotatorModelPoolId,omitempty"`
}

func (r *OrganizationSettingsResource) readGuardrails(ctx context.Context, data *OrganizationSettingsResourceModel, diags *diag.Diagnostics) {
	if data.Guardrails.IsNull() || data.Guardrails.IsUnknown() {
		data.Guardrails = types.ObjectNull(guardrailsAttrTypes)
		return
	}
	status, body, err := chatOpsRaw(r.client.GetGuardrailsDeployment(ctx))
	if err != nil {
		diags.AddError("Guardrails settings read failed", err.Error())
		return
	}
	if status != http.StatusOK {
		diags.AddError("Guardrails settings read failed", fmt.Sprintf("API returned status %d: %s", status, body))
		return
	}
	var wire guardrailsSettingsWire
	if err := json.Unmarshal(body, &wire); err != nil {
		diags.AddError("Invalid guardrails settings response", err.Error())
		return
	}
	// The API stores one of the pool's members as the model and key. They are
	// derived, so only the pool is reported.
	if wire.AnnotatorModelPoolId != nil {
		wire.AnnotatorModelId, wire.AnnotatorLlmApiKeyId = nil, nil
	}
	object, d := types.ObjectValue(guardrailsAttrTypes, map[string]attr.Value{
		"annotator_model_id":       types.StringPointerValue(wire.AnnotatorModelId),
		"annotator_llm_api_key_id": types.StringPointerValue(wire.AnnotatorLlmApiKeyId),
		"annotator_model_pool_id":  types.StringPointerValue(wire.AnnotatorModelPoolId),
	})
	diags.Append(d...)
	data.Guardrails = object
}

// applyGuardrails sends the model and the key together on every change: the
// API checks them as a pair and reads one left out as cleared.
func (r *OrganizationSettingsResource) applyGuardrails(ctx context.Context, plan, prior tftypes.Value, diags *diag.Diagnostics) {
	desired := lookupOrNull(plan, guardrailsAttribute)
	if !desired.IsKnown() || desired.IsNull() || desired.Equal(lookupOrNull(prior, guardrailsAttribute)) {
		return
	}
	var wire guardrailsSettingsWire
	for name, target := range map[string]**string{"annotator_model_id": &wire.AnnotatorModelId, "annotator_llm_api_key_id": &wire.AnnotatorLlmApiKeyId, "annotator_model_pool_id": &wire.AnnotatorModelPoolId} {
		value := lookupOrNull(desired, name)
		if !value.IsKnown() || value.IsNull() {
			continue
		}
		var id string
		if err := value.As(&id); err != nil {
			diags.AddError("Invalid guardrails settings", err.Error())
			return
		}
		*target = &id
	}
	body, err := json.Marshal(wire)
	if err != nil {
		diags.AddError("Guardrails settings update failed", err.Error())
		return
	}
	status, response, err := chatOpsRaw(r.client.UpdateGuardrailsDeploymentWithBody(ctx, "application/json", bytes.NewReader(body)))
	if err != nil {
		diags.AddError("Guardrails settings update failed", err.Error())
		return
	}
	if status != http.StatusOK {
		diags.AddError("Guardrails settings update failed", fmt.Sprintf("API returned status %d: %s", status, response))
	}
}
