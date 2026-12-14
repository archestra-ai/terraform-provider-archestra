package provider

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestFlattenIacManagedLabel(t *testing.T) {
	configured := types.ObjectValueMust(iacManagedLabelAttrTypes, map[string]attr.Value{
		"key":   types.StringValue("managed-by"),
		"value": types.StringValue("terraform"),
	})
	unset := types.ObjectNull(iacManagedLabelAttrTypes)

	cases := []struct {
		name      string
		prior     types.Object
		response  string
		want      types.Object
		wantError bool
	}{
		{"a stored label", unset, `{"iacManagedLabel":{"key":"managed-by","value":"terraform"}}`, configured, false},
		{"the lock is off", configured, `{"iacManagedLabel":null}`, unset, false},
		{"a release without the field, unconfigured", unset, `{}`, unset, false},
		{"a release without the field, configured", configured, `{}`, configured, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var values map[string]json.RawMessage
			if err := json.Unmarshal([]byte(tc.response), &values); err != nil {
				t.Fatal(err)
			}
			data := OrganizationSettingsResourceModel{IacManagedLabel: tc.prior}
			var diags diag.Diagnostics
			flattenIacManagedLabel(&data, values, &diags)
			if diags.HasError() != tc.wantError {
				t.Fatalf("error = %v, want %v: %v", diags.HasError(), tc.wantError, diags)
			}
			if !data.IacManagedLabel.Equal(tc.want) {
				t.Fatalf("label = %v, want %v", data.IacManagedLabel, tc.want)
			}
		})
	}
}
