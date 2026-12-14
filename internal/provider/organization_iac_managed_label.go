package provider

import (
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The IaC-managed label is written with the auth settings and stored as
// one JSON column, so it diffs and is sent as a whole object.
const iacManagedLabelAttribute = "iac_managed_label"

var iacManagedLabelAttrTypes = map[string]attr.Type{
	"key":   types.StringType,
	"value": types.StringType,
}

var iacManagedLabelAttrSpec = AttrSpec{
	TFName: iacManagedLabelAttribute, JSONName: "iacManagedLabel", Kind: AtomicObject,
	Children: []AttrSpec{
		{TFName: "key", JSONName: "key", Kind: Scalar},
		{TFName: "value", JSONName: "value", Kind: Scalar},
	},
}

func iacManagedLabelSchemaAttribute() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:      true,
		Computed:      true,
		PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
		MarkdownDescription: "The label that marks objects as managed as code, such as `managed-by = terraform`. " +
			"Every object carrying it (agents, teams, skills, keys and the rest of the labelled objects) is read-only in the app, though anyone can still use it: only a service account can change it, delete it, or remove the label. " +
			"Put the same label on the objects this configuration manages, and run Terraform with a service account token. " +
			"Only an administrator or a service account can change this setting. Omit to leave it unmanaged.",
		Attributes: map[string]schema.Attribute{
			"key": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Label key, such as `managed-by`.",
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"value": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Label value, such as `terraform`.",
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
			},
		},
	}
}

// flattenIacManagedLabel reads the label from the organization response into
// data. A response without the field comes from a release that cannot lock
// anything, so a configured label is an error there rather than a silent
// no-op.
func flattenIacManagedLabel(data *OrganizationSettingsResourceModel, values map[string]json.RawMessage, diags *diag.Diagnostics) {
	raw, present := values["iacManagedLabel"]
	if !present {
		if !data.IacManagedLabel.IsNull() && !data.IacManagedLabel.IsUnknown() {
			diags.AddAttributeError(
				path.Root(iacManagedLabelAttribute),
				"IaC-managed label not supported",
				"This Archestra release does not return iacManagedLabel, so it cannot lock objects managed as code. Upgrade Archestra, or remove iac_managed_label.",
			)
			return
		}
		data.IacManagedLabel = types.ObjectNull(iacManagedLabelAttrTypes)
		return
	}
	var label *struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(raw, &label); err != nil {
		diags.AddError("Invalid Organization Response", "Unexpected type for iacManagedLabel.")
		return
	}
	if label == nil {
		data.IacManagedLabel = types.ObjectNull(iacManagedLabelAttrTypes)
		return
	}
	value, d := types.ObjectValue(iacManagedLabelAttrTypes, map[string]attr.Value{
		"key":   types.StringValue(label.Key),
		"value": types.StringValue(label.Value),
	})
	diags.Append(d...)
	if !d.HasError() {
		data.IacManagedLabel = value
	}
}
