package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfresource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const (
	testVertexProject  = "example-project-123"
	testVertexProvider = "//iam.googleapis.com/projects/123456789/locations/global/workloadIdentityPools/example-pool/providers/example-oidc"
	testVertexAccount  = "vertex@example-project-123.iam.gserviceaccount.com"
)

func vertexAiSettingsObject(t *testing.T, project, location, provider, account types.String) types.Object {
	t.Helper()
	object, diags := types.ObjectValue(vertexAiSettingsAttrTypes, map[string]attr.Value{
		"project": project, "location": location, "workload_identity_provider": provider, "service_account": account,
	})
	if diags.HasError() {
		t.Fatal(diags)
	}
	return object
}

func TestVertexAiSettingsValidationMirrorsAPIRefusals(t *testing.T) {
	null := types.StringNull()
	settings := vertexAiSettingsObject(t, types.StringValue(testVertexProject), types.StringValue("us-central1"), null, null)
	federated := vertexAiSettingsObject(t, null, null, types.StringValue(testVertexProvider), types.StringValue(testVertexAccount))
	accountOnly := vertexAiSettingsObject(t, null, null, null, types.StringValue(testVertexAccount))
	empty := vertexAiSettingsObject(t, null, null, null, null)
	for _, tc := range []struct {
		name     string
		data     LLMProviderApiKeyResourceModel
		wantFail bool
	}{
		{"keyless gemini", LLMProviderApiKeyResourceModel{LLMProvider: types.StringValue("gemini"), ApiKey: null, VertexAiSettings: settings}, false},
		{"federated", LLMProviderApiKeyResourceModel{LLMProvider: types.StringValue("gemini"), ApiKey: null, VertexAiSettings: federated}, false},
		{"unset", LLMProviderApiKeyResourceModel{LLMProvider: types.StringValue("openai"), ApiKey: types.StringValue("k"), VertexAiSettings: types.ObjectNull(vertexAiSettingsAttrTypes)}, false},
		{"other provider", LLMProviderApiKeyResourceModel{LLMProvider: types.StringValue("openai"), ApiKey: null, VertexAiSettings: settings}, true},
		{"with api key", LLMProviderApiKeyResourceModel{LLMProvider: types.StringValue("gemini"), ApiKey: types.StringValue("k"), VertexAiSettings: settings}, true},
		{"empty settings", LLMProviderApiKeyResourceModel{LLMProvider: types.StringValue("gemini"), ApiKey: null, VertexAiSettings: empty}, true},
		{"service account without provider", LLMProviderApiKeyResourceModel{LLMProvider: types.StringValue("gemini"), ApiKey: null, VertexAiSettings: accountOnly}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var diags diag.Diagnostics
			validateVertexAiSettings(&tc.data, &diags)
			if diags.HasError() != tc.wantFail {
				t.Fatalf("validation error = %v, want %v: %v", diags.HasError(), tc.wantFail, diags)
			}
		})
	}
}

func TestVertexAiSettingsConfigValidation(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"other provider", `llm_provider = "openai"`, "Invalid Credential Provider"},
		{"api key", "llm_provider = \"gemini\"\n api_key = \"synthetic\"", "Conflicting Credentials"},
		{"bad project", "llm_provider = \"gemini\"\n vertex_ai_settings = { project = \"Not_A_Project\" }", "must be a Google Cloud project ID"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			settings := fmt.Sprintf("vertex_ai_settings = { project = %q }", testVertexProject)
			if regexp.MustCompile(`vertex_ai_settings`).MatchString(tc.body) {
				settings = ""
			}
			config := fmt.Sprintf(`provider "archestra" {
 base_url = "http://127.0.0.1:9"
 api_key = "fixture-key"
}
resource "archestra_model_provider" "test" {
 name = "keyless"
 %s
 %s
}`, tc.body, settings)
			tfresource.UnitTest(t, tfresource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps:                    []tfresource.TestStep{{Config: config, PlanOnly: true, ExpectError: regexp.MustCompile(regexp.QuoteMeta(tc.want))}},
			})
		})
	}
}

func TestVertexAiSettingsFlattenNullsEmpty(t *testing.T) {
	var diags diag.Diagnostics
	project, location := testVertexProject, "global"
	got := flattenVertexAiSettings(&vertexAiSettingsWire{Project: &project, Location: &location}, &diags)
	want := vertexAiSettingsObject(t, types.StringValue(project), types.StringValue(location), types.StringNull(), types.StringNull())
	if diags.HasError() || !got.Equal(want) {
		t.Fatalf("unexpected settings %v: %v", got, diags)
	}
	if !flattenVertexAiSettings(nil, &diags).IsNull() || !flattenVertexAiSettings(&vertexAiSettingsWire{}, &diags).IsNull() {
		t.Fatal("absent or empty settings must read as null")
	}
}

func TestVertexAiSettingsMergePatch(t *testing.T) {
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	(&LLMProviderApiKeyResource{}).Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	state := func(settings types.Object) tftypes.Value {
		t.Helper()
		s := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil)}
		if diags := s.Set(ctx, &LLMProviderApiKeyResourceModel{
			Name: types.StringValue("k"), LLMProvider: types.StringValue("gemini"), VertexAiSettings: settings,
			AzureIdentity: types.ObjectNull(azureIdentityAttrTypes), InitialGrants: types.SetNull(permissionGrantObjectType), ExtraHeaders: types.MapNull(types.StringType), ExtraHeadersWO: types.MapNull(types.StringType),
		}); diags.HasError() {
			t.Fatal(diags)
		}
		return s.Raw
	}
	settings := vertexAiSettingsObject(t, types.StringValue(testVertexProject), types.StringNull(), types.StringValue(testVertexProvider), types.StringNull())
	unset := state(types.ObjectNull(vertexAiSettingsAttrTypes))
	set := state(settings)

	var diags diag.Diagnostics
	created := MergePatch(ctx, set, tftypes.NewValue(set.Type(), nil), llmProviderApiKeyAttrSpec, &diags)
	encoded, _ := json.Marshal(created["vertexAiSettings"])
	if string(encoded) != `{"project":"`+testVertexProject+`","workloadIdentityProvider":"`+testVertexProvider+`"}` {
		t.Fatalf("create sent %s", encoded)
	}
	if _, sent := MergePatch(ctx, unset, tftypes.NewValue(unset.Type(), nil), llmProviderApiKeyAttrSpec, &diags)["vertexAiSettings"]; sent {
		t.Fatal("unset settings must not be sent on create")
	}
	cleared := MergePatch(ctx, unset, set, llmProviderApiKeyAttrSpec, &diags)
	if value, sent := cleared["vertexAiSettings"]; !sent || value != nil {
		t.Fatal("removing the settings must send null to clear them")
	}
	if diags.HasError() {
		t.Fatal(diags)
	}
}
