package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// testAccRestoreGuardrailsSettings puts the annotator's model back when the
// test ends: destroy leaves it as the last step set it.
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
	var settings struct {
		AnnotatorModelId     *string `json:"annotatorModelId"`
		AnnotatorLlmApiKeyId *string `json:"annotatorLlmApiKeyId"`
	}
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

// The annotator is pinned to a key and model, imported and unpinned, with no
// drift in between.
func TestAccGuardrailsSettingsResource(t *testing.T) {
	if os.Getenv("TF_ACC") != "" && !testAccAPIVersionAtLeast(t, "1.4.0-rc.52") {
		t.Skip("The annotator's model needs API 1.4.0-rc.52 or later")
	}
	modelID, provider, keyName := testAccFirstModelWithKey(t)
	testAccRestoreGuardrailsSettings(t)
	const name = "archestra_guardrails_settings.test"
	pinned := fmt.Sprintf(`
data "archestra_model" "test" {
  model_id     = %[1]q
  llm_provider = %[2]q
}

data "archestra_model_provider" "test" {
  name         = %[3]q
  llm_provider = data.archestra_model.test.llm_provider
}

resource "archestra_guardrails_settings" "test" {
  annotator_model_id       = data.archestra_model.test.id
  annotator_llm_api_key_id = data.archestra_model_provider.test.id
}
`, modelID, provider, keyName)
	const unpinned = `resource "archestra_guardrails_settings" "test" {}`
	empty := plancheck.ExpectEmptyPlan()
	resource.Test(t, resource.TestCase{PreCheck: func() { testAccPreCheck(t) }, ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: pinned, Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(name, "id", guardrailsSettingsID),
			resource.TestCheckResourceAttrPair(name, "annotator_model_id", "data.archestra_model.test", "id"),
			resource.TestCheckResourceAttrPair(name, "annotator_llm_api_key_id", "data.archestra_model_provider.test", "id"),
		)},
		{Config: pinned, ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{empty}}},
		{ResourceName: name, ImportState: true, ImportStateVerify: true},
		{Config: unpinned, Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckNoResourceAttr(name, "annotator_model_id"),
			resource.TestCheckNoResourceAttr(name, "annotator_llm_api_key_id"),
		)},
		{Config: unpinned, ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{empty}}},
	}})
}
