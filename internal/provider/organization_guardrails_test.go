package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// The model and the key always travel together, an empty block clears both,
// and an omitted block neither reads nor writes.
func TestGuardrailsSettingsCalls(t *testing.T) {
	const model, key, pool = "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222", "33333333-3333-4333-8333-333333333333"
	stored := `{"annotatorModelId":null,"annotatorLlmApiKeyId":null}`
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		calls++
		if req.URL.Path != "/api/guardrails-deployment" {
			t.Errorf("request %s %s", req.Method, req.URL.Path)
		}
		if req.Method == http.MethodPut {
			body, _ := io.ReadAll(req.Body)
			stored = string(body)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, stored)
	}))
	defer server.Close()
	api, err := client.NewClientWithResponses(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	r := &OrganizationSettingsResource{client: api}
	ctx := context.Background()
	block := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"annotator_model_id": tftypes.String, "annotator_llm_api_key_id": tftypes.String, "annotator_model_pool_id": tftypes.String}}
	root := tftypes.Object{AttributeTypes: map[string]tftypes.Type{guardrailsAttribute: block}}
	plan := func(value any) tftypes.Value {
		return tftypes.NewValue(root, map[string]tftypes.Value{guardrailsAttribute: tftypes.NewValue(block, value)})
	}
	pinned := plan(map[string]tftypes.Value{"annotator_model_id": tftypes.NewValue(tftypes.String, model), "annotator_llm_api_key_id": tftypes.NewValue(tftypes.String, key), "annotator_model_pool_id": tftypes.NewValue(tftypes.String, nil)})
	cleared := plan(map[string]tftypes.Value{"annotator_model_id": tftypes.NewValue(tftypes.String, nil), "annotator_llm_api_key_id": tftypes.NewValue(tftypes.String, nil), "annotator_model_pool_id": tftypes.NewValue(tftypes.String, nil)})
	pooled := plan(map[string]tftypes.Value{"annotator_model_id": tftypes.NewValue(tftypes.String, nil), "annotator_llm_api_key_id": tftypes.NewValue(tftypes.String, nil), "annotator_model_pool_id": tftypes.NewValue(tftypes.String, pool)})
	unmanaged := plan(nil)

	var diags diag.Diagnostics
	r.applyGuardrails(ctx, unmanaged, tftypes.NewValue(root, nil), &diags)
	data := OrganizationSettingsResourceModel{Guardrails: types.ObjectNull(guardrailsAttrTypes)}
	r.readGuardrails(ctx, &data, &diags)
	if diags.HasError() || calls != 0 || !data.Guardrails.IsNull() {
		t.Fatalf("an omitted block made %d calls, state %v, diags %v", calls, data.Guardrails, diags)
	}

	r.applyGuardrails(ctx, pinned, unmanaged, &diags)
	if diags.HasError() || stored != fmt.Sprintf(`{"annotatorModelId":%q,"annotatorLlmApiKeyId":%q}`, model, key) {
		t.Fatalf("pinned body %s, diags %v", stored, diags)
	}
	data.Guardrails = types.ObjectValueMust(guardrailsAttrTypes, map[string]attr.Value{"annotator_model_id": types.StringUnknown(), "annotator_llm_api_key_id": types.StringUnknown(), "annotator_model_pool_id": types.StringUnknown()})
	r.readGuardrails(ctx, &data, &diags)
	if got := data.Guardrails.Attributes(); diags.HasError() || !got["annotator_model_id"].Equal(types.StringValue(model)) || !got["annotator_llm_api_key_id"].Equal(types.StringValue(key)) {
		t.Fatalf("read %v, diags %v", data.Guardrails, diags)
	}

	before := calls
	r.applyGuardrails(ctx, pinned, pinned, &diags)
	if calls != before {
		t.Fatal("an unchanged block was sent")
	}

	r.applyGuardrails(ctx, cleared, pinned, &diags)
	if diags.HasError() || stored != `{"annotatorModelId":null,"annotatorLlmApiKeyId":null}` {
		t.Fatalf("cleared body %s, diags %v", stored, diags)
	}
	r.readGuardrails(ctx, &data, &diags)
	if got := data.Guardrails.Attributes(); diags.HasError() || !got["annotator_model_id"].IsNull() || !got["annotator_llm_api_key_id"].IsNull() {
		t.Fatalf("read after clearing %v, diags %v", data.Guardrails, diags)
	}

	r.applyGuardrails(ctx, pooled, cleared, &diags)
	if diags.HasError() || stored != fmt.Sprintf(`{"annotatorModelId":null,"annotatorLlmApiKeyId":null,"annotatorModelPoolId":%q}`, pool) {
		t.Fatalf("pooled body %s, diags %v", stored, diags)
	}
	// The API answers with the member it anchored the pool on.
	stored = fmt.Sprintf(`{"annotatorModelId":%q,"annotatorLlmApiKeyId":%q,"annotatorModelPoolId":%q}`, model, key, pool)
	r.readGuardrails(ctx, &data, &diags)
	if got := data.Guardrails.Attributes(); diags.HasError() || !got["annotator_model_id"].IsNull() || !got["annotator_llm_api_key_id"].IsNull() || !got["annotator_model_pool_id"].Equal(types.StringValue(pool)) {
		t.Fatalf("read of a pool %v, diags %v", data.Guardrails, diags)
	}
}

// testAccRestoreGuardrailsSettings puts the annotator's model back when the
// test ends: the organization's settings outlive the resource.
func testAccRestoreGuardrailsSettings(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		return
	}
	apiKey := os.Getenv("ARCHESTRA_API_KEY")
	c, err := client.NewClientWithResponses(os.Getenv("ARCHESTRA_BASE_URL"), client.WithRequestEditorFn(func(_ context.Context, req *http.Request) error {
		req.Header.Set("Authorization", apiKey)
		return nil
	}))
	if err != nil {
		t.Fatalf("Unable to create client: %s", err)
	}
	current, err := c.GetGuardrailsDeploymentWithResponse(t.Context())
	if err != nil || current.StatusCode() != 200 {
		t.Fatalf("Unable to read the guardrails settings: %v", err)
	}
	var settings guardrailsSettingsWire
	if err := json.Unmarshal(current.Body, &settings); err != nil {
		t.Fatalf("Unable to decode the guardrails settings: %s", err)
	}
	original, err := json.Marshal(settings)
	if err != nil {
		t.Fatalf("Unable to encode the original settings: %s", err)
	}
	t.Cleanup(func() {
		restored, err := c.UpdateGuardrailsDeploymentWithBodyWithResponse(context.Background(), "application/json", bytes.NewReader(original))
		if err != nil || restored.StatusCode() != 200 {
			t.Errorf("Unable to restore the guardrails settings: %v", err)
		}
	})
}

// The annotator is pinned to a key and model, returned to the default with an
// empty block and left alone once the block is gone.
func TestAccOrganizationSettingsGuardrails(t *testing.T) {
	if os.Getenv("TF_ACC") != "" && !testAccAPIVersionAtLeast(t, "1.4.0-rc.52") {
		t.Skip("The annotator's model needs API 1.4.0-rc.52 or later")
	}
	modelID, provider, keyName := testAccFirstModelWithKey(t)
	testAccRestoreGuardrailsSettings(t)
	const name = "archestra_organization_settings.test"
	config := func(guardrails string) string {
		return fmt.Sprintf(`
data "archestra_model" "test" {
  model_id     = %[1]q
  llm_provider = %[2]q
}

data "archestra_model_provider" "test" {
  name         = %[3]q
  llm_provider = data.archestra_model.test.llm_provider
}

resource "archestra_organization_settings" "test" {
  %[4]s
}
`, modelID, provider, keyName, guardrails)
	}
	pinned := config(`guardrails = {
    annotator_model_id       = data.archestra_model.test.id
    annotator_llm_api_key_id = data.archestra_model_provider.test.id
  }`)
	cleared := config(`guardrails = {}`)
	empty := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}
	resource.Test(t, resource.TestCase{PreCheck: func() { testAccPreCheck(t) }, ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: pinned, Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttrPair(name, "guardrails.annotator_model_id", "data.archestra_model.test", "id"),
			resource.TestCheckResourceAttrPair(name, "guardrails.annotator_llm_api_key_id", "data.archestra_model_provider.test", "id"),
		)},
		{Config: pinned, ConfigPlanChecks: empty},
		{Config: cleared, Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckNoResourceAttr(name, "guardrails.annotator_model_id"),
			resource.TestCheckNoResourceAttr(name, "guardrails.annotator_llm_api_key_id"),
		)},
		{Config: cleared, ConfigPlanChecks: empty},
		// Dropping the block only takes it out of state.
		{Config: config(""), Check: resource.TestCheckNoResourceAttr(name, "guardrails.%")},
		{Config: config(""), ConfigPlanChecks: empty},
	}})
}
