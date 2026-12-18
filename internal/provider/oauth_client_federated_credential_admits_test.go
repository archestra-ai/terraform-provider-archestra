package provider

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestOauthClientFederatedCredentialValidateConfig(t *testing.T) {
	t.Parallel()
	r := &OauthClientFederatedCredentialResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	objectType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatal("object schema expected")
	}
	for _, tc := range []struct {
		name                      string
		admits, audience, subject any
		wantError                 string
	}{
		{name: "default one workload", audience: "aud", subject: "sub"},
		{name: "one workload", admits: "subject", audience: "aud", subject: "sub"},
		{name: "any agent", admits: "any_agent"},
		{name: "one workload without subject", audience: "aud", wantError: "subject is required"},
		{name: "any agent with audience", admits: "any_agent", audience: "aud", wantError: "audience applies only"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			values := map[string]tftypes.Value{}
			for name, attrType := range objectType.AttributeTypes {
				values[name] = tftypes.NewValue(attrType, nil)
			}
			values["admits"] = tftypes.NewValue(tftypes.String, tc.admits)
			values["audience"] = tftypes.NewValue(tftypes.String, tc.audience)
			values["subject"] = tftypes.NewValue(tftypes.String, tc.subject)
			req := resource.ValidateConfigRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, values)}}
			var resp resource.ValidateConfigResponse
			r.ValidateConfig(context.Background(), req, &resp)
			got := fmt.Sprint(resp.Diagnostics)
			if tc.wantError == "" && resp.Diagnostics.HasError() || tc.wantError != "" && !strings.Contains(got, tc.wantError) {
				t.Errorf("diagnostics = %s, want %q", got, tc.wantError)
			}
		})
	}
}

func TestAdmitsSubjectWhenRemoved(t *testing.T) {
	t.Parallel()
	existing := tftypes.NewValue(tftypes.Object{}, map[string]tftypes.Value{})
	creating := tftypes.NewValue(tftypes.Object{}, nil)
	for _, tc := range []struct {
		name   string
		config types.String
		state  types.String
		raw    tftypes.Value
		want   types.String
	}{
		{"configured", types.StringValue("any_agent"), types.StringValue("subject"), existing, types.StringValue("any_agent")},
		{"create leaves the default to the API", types.StringNull(), types.StringNull(), creating, types.StringUnknown()},
		{"removed", types.StringNull(), types.StringValue("any_agent"), existing, types.StringValue("subject")},
		{"release without admits", types.StringNull(), types.StringNull(), existing, types.StringNull()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan := tc.config
			if plan.IsNull() {
				plan = types.StringUnknown()
			}
			req := planmodifier.StringRequest{ConfigValue: tc.config, StateValue: tc.state, PlanValue: plan, State: tfsdk.State{Raw: tc.raw}}
			resp := planmodifier.StringResponse{PlanValue: plan}
			admitsSubjectWhenRemoved{}.PlanModifyString(context.Background(), req, &resp)
			if !resp.PlanValue.Equal(tc.want) {
				t.Errorf("plan = %s, want %s", resp.PlanValue, tc.want)
			}
		})
	}
}
