package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"testing"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// organizationModelPoolMinimumAPIVersion is the first Archestra release whose
// organization default model and guardrails annotator accept a model pool.
const organizationModelPoolMinimumAPIVersion = "1.6.0-rc.10"

// Terraform plans against an API that derives the default model and key from
// the pool, as the platform does, and leaves the pool when any of the others is
// picked.
func TestOrganizationDefaultModelPoolPlanning(t *testing.T) {
	const (
		poolA, poolB   = "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"
		modelA, modelB = "33333333-3333-4333-8333-333333333333", "44444444-4444-4444-8444-444444444444"
		keyA, keyB     = "55555555-5555-4555-8555-555555555555", "66666666-6666-4666-8666-666666666666"
		router         = "77777777-7777-4777-8777-777777777777"
	)
	anchors := map[string][2]string{poolA: {modelA, keyA}, poolB: {modelB, keyB}}
	organization := map[string]any{
		"id": "org", "name": "Org", "slug": "org", "createdAt": "2026-01-01T00:00:00Z", "customFont": "lato", "theme": "cosmic-night",
		"defaultModelId": modelB, "defaultLlmApiKeyId": keyB, "defaultAutoRouterId": router, "defaultModelPoolId": nil,
	}
	var sent map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch req.Method + " " + req.URL.Path {
		case "GET /health":
			fmt.Fprint(w, `{"version":"1.6.0-rc.10"}`)
			return
		case "GET /api/organization", "PATCH /api/organization/appearance-settings":
		case "PATCH /api/organization/agent-settings":
			sent = map[string]any{}
			if err := json.NewDecoder(req.Body).Decode(&sent); err != nil {
				t.Error(err)
			}
			for name, value := range sent {
				organization[name] = value
			}
			if pool, ok := sent["defaultModelPoolId"].(string); ok {
				organization["defaultModelId"], organization["defaultLlmApiKeyId"] = anchors[pool][0], anchors[pool][1]
				organization["defaultAutoRouterId"] = nil
			} else if len(sent) > 0 {
				organization["defaultModelPoolId"] = nil
			}
		default:
			// Settings this configuration leaves unmanaged.
			if req.Method != http.MethodGet {
				t.Errorf("unexpected write %s %s", req.Method, req.URL.Path)
			}
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{}`)
			return
		}
		if err := json.NewEncoder(w).Encode(organization); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()

	const name = "archestra_organization_settings.test"
	config := func(settings string) string {
		return fmt.Sprintf(`provider "archestra" {
  base_url = %q
  api_key  = "fixture-key"
}
resource "archestra_organization_settings" "test" {
  %s
}`, server.URL, settings)
	}
	attributes := func(pool, model, key, router string) resource.TestCheckFunc {
		checks := []resource.TestCheckFunc{}
		for attribute, want := range map[string]string{"default_model_pool_id": pool, "default_model_id": model, "default_llm_api_key_id": key, "default_auto_router_id": router} {
			if want == "" {
				checks = append(checks, resource.TestCheckNoResourceAttr(name, attribute))
				continue
			}
			checks = append(checks, resource.TestCheckResourceAttr(name, attribute, want))
		}
		return resource.ComposeAggregateTestCheckFunc(checks...)
	}
	planned := func(check plancheck.PlanCheck) resource.ConfigPlanChecks {
		return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{check}}
	}
	onPoolA := config(fmt.Sprintf(`default_model_pool_id = %q`, poolA))
	onAnchorOfB := config(fmt.Sprintf("default_model_id = %q\n  default_llm_api_key_id = %q", modelB, keyB))
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config(fmt.Sprintf("default_model_pool_id = %q\n  default_model_id = %q", poolA, modelA)), ExpectError: regexp.MustCompile("Invalid Attribute Combination")},
		{Config: config(""), Check: attributes("", modelB, keyB, router)},
		{Config: onPoolA, ConfigPlanChecks: planned(plancheck.ExpectUnknownValue(name, tfjsonpath.New("default_model_id"))), Check: attributes(poolA, modelA, keyA, "")},
		{Config: onPoolA, ConfigPlanChecks: planned(plancheck.ExpectEmptyPlan())},
		{ResourceName: name, ImportState: true, ImportStateVerify: true},
		{Config: config(fmt.Sprintf(`default_model_pool_id = %q`, poolB)), Check: attributes(poolB, modelB, keyB, "")},
		// Omitting every one of them keeps the pool.
		{Config: config(""), ConfigPlanChecks: planned(plancheck.ExpectEmptyPlan()), Check: attributes(poolB, modelB, keyB, "")},
		// The member the pool is anchored on, picked directly, still leaves it.
		{Config: onAnchorOfB, ConfigPlanChecks: planned(plancheck.ExpectKnownValue(name, tfjsonpath.New("default_model_pool_id"), knownvalue.Null())), Check: attributes("", modelB, keyB, "")},
		{Config: onAnchorOfB, ConfigPlanChecks: planned(plancheck.ExpectEmptyPlan())},
		{Config: onPoolA, Check: attributes(poolA, modelA, keyA, "")},
		{Config: config(fmt.Sprintf(`default_auto_router_id = %q`, router)), Check: attributes("", modelA, keyA, router)},
	}})
	if len(sent) != 2 || sent["defaultAutoRouterId"] != router || sent["defaultModelPoolId"] != nil {
		t.Errorf("leaving the pool for a router sent %v", sent)
	}
}

// testAccRestoreDefaultModel puts the organization's default model back when
// the test ends: the organization's settings outlive the resource.
func testAccRestoreDefaultModel(t *testing.T) {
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
	current, err := c.GetOrganizationWithResponse(t.Context(), nil)
	if err != nil || current.JSON200 == nil {
		t.Fatalf("Unable to read the organization: %v", err)
	}
	original, err := json.Marshal(map[string]any{
		"defaultModelId":      current.JSON200.DefaultModelId,
		"defaultLlmApiKeyId":  current.JSON200.DefaultLlmApiKeyId,
		"defaultAutoRouterId": current.JSON200.DefaultAutoRouterId,
		"defaultModelPoolId":  current.JSON200.DefaultModelPoolId,
	})
	if err != nil {
		t.Fatalf("Unable to encode the original default model: %s", err)
	}
	t.Cleanup(func() {
		restored, err := c.UpdateAgentSettingsWithBodyWithResponse(context.Background(), "application/json", bytes.NewReader(original))
		if err != nil {
			t.Errorf("Unable to restore the default model: %s", err)
		} else if restored.StatusCode() != http.StatusOK {
			t.Errorf("Unable to restore the default model: HTTP %d: %s", restored.StatusCode(), restored.Body)
		}
	})
}

// The default model and the annotator move between pools, then back to a model
// and key.
func TestAccOrganizationSettingsModelPools(t *testing.T) {
	if os.Getenv("TF_ACC") != "" && !testAccAPIVersionAtLeast(t, organizationModelPoolMinimumAPIVersion) {
		t.Skipf("Model pools on organization settings need Archestra %s or later", organizationModelPoolMinimumAPIVersion)
	}
	modelID, provider, keyName := testAccFirstModelWithKey(t)
	first, second, firstKey, secondKey := testAccModelPoolFixtures(t)
	testAccRestoreDefaultModel(t)
	testAccRestoreGuardrailsSettings(t)
	const name = "archestra_organization_settings.test"
	config := func(settings string) string {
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
`, modelID, provider, keyName, settings)
	}
	pooled := func(pool string) string {
		return config(fmt.Sprintf("default_model_pool_id = %[1]q\n  guardrails = { annotator_model_pool_id = %[1]q }", pool))
	}
	direct := config(`default_model_id       = data.archestra_model.test.id
  default_llm_api_key_id = data.archestra_model_provider.test.id
  guardrails = {
    annotator_model_id       = data.archestra_model.test.id
    annotator_llm_api_key_id = data.archestra_model_provider.test.id
  }`)
	onPool := func(pool, key string) resource.TestCheckFunc {
		return resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(name, "default_model_pool_id", pool),
			resource.TestCheckResourceAttr(name, "default_llm_api_key_id", key),
			resource.TestCheckResourceAttrSet(name, "default_model_id"),
			resource.TestCheckResourceAttr(name, "guardrails.annotator_model_pool_id", pool),
			resource.TestCheckNoResourceAttr(name, "guardrails.annotator_model_id"),
			resource.TestCheckNoResourceAttr(name, "guardrails.annotator_llm_api_key_id"),
		)
	}
	empty := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}
	resource.Test(t, resource.TestCase{PreCheck: func() { testAccPreCheck(t) }, ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: pooled(first), Check: onPool(first, firstKey)},
		{Config: pooled(first), ConfigPlanChecks: empty},
		// Import leaves the unmanaged guardrails block out of state.
		{ResourceName: name, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"guardrails"}},
		{Config: pooled(second), Check: onPool(second, secondKey)},
		{Config: pooled(second), ConfigPlanChecks: empty},
		{Config: direct, Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckNoResourceAttr(name, "default_model_pool_id"),
			resource.TestCheckResourceAttrPair(name, "default_model_id", "data.archestra_model.test", "id"),
			resource.TestCheckNoResourceAttr(name, "guardrails.annotator_model_pool_id"),
			resource.TestCheckResourceAttrPair(name, "guardrails.annotator_model_id", "data.archestra_model.test", "id"),
		)},
		{Config: direct, ConfigPlanChecks: empty},
	}})
}
