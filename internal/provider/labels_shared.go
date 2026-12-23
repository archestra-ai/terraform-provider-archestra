package provider

import (
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// apiLabel is a label as the API returns it, in the generated client's shape.
type apiLabel = struct {
	Key     string              `json:"key"`
	KeyId   *openapi_types.UUID `json:"keyId,omitempty"`
	Value   string              `json:"value"`
	ValueId *openapi_types.UUID `json:"valueId,omitempty"`
}

// iacLabelsAttribute is the `labels` attribute of an object the organization's
// `iac_managed_label` can lock. noun names the object, such as "role".
func iacLabelsAttribute(noun string) schema.SetNestedAttribute {
	return schema.SetNestedAttribute{
		Optional:            true,
		MarkdownDescription: fmt.Sprintf("Key/value labels on the %[1]s. The organization's `iac_managed_label` among them makes the %[1]s read-only in the app.", noun),
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"key":   schema.StringAttribute{Required: true, MarkdownDescription: "Label key."},
				"value": schema.StringAttribute{Required: true, MarkdownDescription: "Label value."},
			},
		},
	}
}

// iacLabelsAttrSpec pairs with iacLabelsAttribute. A patch built with it goes
// through encodeRemovedLabels before it is sent.
var iacLabelsAttrSpec = AttrSpec{
	TFName: "labels", JSONName: "labels", Kind: Set,
	Children: []AttrSpec{
		{TFName: "key", JSONName: "key", Kind: Scalar},
		{TFName: "value", JSONName: "value", Kind: Scalar},
	},
}

// encodeRemovedLabels sends removed labels as an empty list: the API takes a
// label list, never null.
func encodeRemovedLabels(patch map[string]any) {
	if labels, sent := patch["labels"]; sent && labels == nil {
		patch["labels"] = []any{}
	}
}

// requireLabelsSaved reports a release that drops the labels it was sent
// without an error, which Terraform would call an inconsistent result.
func requireLabelsSaved(patch map[string]any, planned, saved []AgentLabelModel, noun string, diags *diag.Diagnostics) {
	if _, sent := patch["labels"]; !sent || diags.HasError() || sameAgentLabels(planned, saved) {
		return
	}
	diags.AddAttributeError(
		path.Root("labels"),
		fmt.Sprintf("Labels not supported on a %s", noun),
		fmt.Sprintf("This Archestra release did not save the labels of the %s. Upgrade Archestra, or remove labels.", noun),
	)
}

// sameAgentLabels compares two label sets by key and value, in any order.
func sameAgentLabels(a, b []AgentLabelModel) bool {
	if len(a) != len(b) {
		return false
	}
	values := make(map[types.String]types.String, len(a))
	for _, label := range a {
		values[label.Key] = label.Value
	}
	for _, label := range b {
		if value, ok := values[label.Key]; !ok || !value.Equal(label.Value) {
			return false
		}
	}
	return true
}

// labelsFromBody reads the labels of a response body holding one object.
func labelsFromBody(prior []AgentLabelModel, body []byte, diags *diag.Diagnostics) []AgentLabelModel {
	var src struct {
		Labels []apiLabel `json:"labels"`
	}
	if err := json.Unmarshal(body, &src); err != nil {
		diags.AddError("API Response Decode Error", "Unable to decode labels: "+err.Error())
		return prior
	}
	return flattenAgentLabels(prior, src.Labels)
}
