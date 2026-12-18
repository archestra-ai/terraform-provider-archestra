package provider

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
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

// A release without workload identity providers sends no providerId, admits
// or agentCount; reading its list must leave them null, not zero values.
func TestFederatedCredentialReadFromOlderRelease(t *testing.T) {
	t.Parallel()
	list := []byte(`[
		{"id": "00000000-0000-4000-8000-000000000001", "oauthClientId": "client", "name": "other", "issuer": "https://a.example.com", "audience": "a", "subject": "s", "claimConditions": {}, "lastUsedAt": null, "createdAt": "2026-12-18T10:00:00.000Z", "updatedAt": "2026-12-18T10:00:00.000Z"},
		{"id": "00000000-0000-4000-8000-000000000002", "oauthClientId": "client", "name": "main", "issuer": "https://token.actions.githubusercontent.com", "audience": "a", "subject": "s", "claimConditions": {}, "lastUsedAt": null, "createdAt": "2026-12-18T10:00:00.000Z", "updatedAt": "2026-12-18T10:00:00.000Z"}
	]`)
	body, found, err := federatedCredentialFromList(list, "00000000-0000-4000-8000-000000000002")
	if err != nil || !found {
		t.Fatalf("found=%v err=%v", found, err)
	}
	var data OauthClientFederatedCredentialResourceModel
	var diags diag.Diagnostics
	(&OauthClientFederatedCredentialResource{}).flatten(context.Background(), &data, body, &diags)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if data.Name.ValueString() != "main" || !data.ProviderID.IsNull() || !data.Admits.IsNull() || !data.AgentCount.IsNull() {
		t.Errorf("got name=%s provider_id=%s admits=%s agent_count=%s", data.Name, data.ProviderID, data.Admits, data.AgentCount)
	}
	if _, found, _ := federatedCredentialFromList(list, "00000000-0000-4000-8000-000000000009"); found {
		t.Error("a missing credential was found")
	}
}
