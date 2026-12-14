package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestScheduleTriggerValidationRequiresNameWithoutProject(t *testing.T) {
	ctx := context.Background()
	r := &ScheduleTriggerResource{}
	var schemaResponse resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResponse)
	rootType, ok := schemaResponse.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("expected object resource schema")
	}
	str := func(v any) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }
	cases := []struct {
		name      string
		projectID tftypes.Value
		nameValue tftypes.Value
		wantError bool
	}{
		{"neither", str(nil), str(nil), true},
		{"project without name", str("00000000-0000-4000-8000-000000000000"), str(nil), false},
		{"name without project", str(nil), str("Nightly sweep"), false},
		{"unknown project without name", str(tftypes.UnknownValue), str(nil), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			values := make(map[string]tftypes.Value)
			for attr, typ := range rootType.AttributeTypes {
				values[attr] = tftypes.NewValue(typ, nil)
			}
			values["project_id"] = tc.projectID
			values["name"] = tc.nameValue
			var response resource.ValidateConfigResponse
			r.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: tfsdk.Config{
				Schema: schemaResponse.Schema,
				Raw:    tftypes.NewValue(rootType, values),
			}}, &response)
			if got := response.Diagnostics.HasError(); got != tc.wantError {
				t.Fatalf("error = %v, want %v: %v", got, tc.wantError, response.Diagnostics)
			}
		})
	}
}
