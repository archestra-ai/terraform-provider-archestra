package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"testing"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

const testAccBuiltInAgentName = "chat-title-generation-subagent"

// testAccRestoreBuiltInAgent puts the built-in agent's key, model and system
// prompt back when the test ends: destroy leaves them as the last step set them,
// and the agent is shared by every test on the stack.
func testAccRestoreBuiltInAgent(t *testing.T, name string) {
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
	kind := client.GetAgentsParamsAgentType("agent")
	includeBuiltIn, limit := true, 100
	listing, err := c.GetAgentsWithResponse(t.Context(), &client.GetAgentsParams{AgentType: &kind, IncludeBuiltIn: &includeBuiltIn, Limit: &limit})
	if err != nil || listing.StatusCode() != 200 {
		t.Fatalf("Unable to list agents: %v", err)
	}
	var page struct {
		Data []struct {
			ID           uuid.UUID `json:"id"`
			SystemPrompt *string   `json:"systemPrompt"`
			Labels       []struct {
				Key   string `json:"key"`
				Value string `json:"value"`
			} `json:"labels"`
			LlmApiKeyId        *string          `json:"llmApiKeyId"`
			ModelId            *string          `json:"modelId"`
			BuiltInAgentConfig *json.RawMessage `json:"builtInAgentConfig"`
		} `json:"data"`
	}
	if err := json.Unmarshal(listing.Body, &page); err != nil {
		t.Fatalf("Unable to decode the agent listing: %s", err)
	}
	for _, agent := range page.Data {
		if builtInAgentName(agent.BuiltInAgentConfig) != name {
			continue
		}
		labels := make([]map[string]string, 0, len(agent.Labels))
		for _, label := range agent.Labels {
			labels = append(labels, map[string]string{"key": label.Key, "value": label.Value})
		}
		original, err := json.Marshal(map[string]any{"systemPrompt": agent.SystemPrompt, "llmApiKeyId": agent.LlmApiKeyId, "modelId": agent.ModelId, "labels": labels})
		if err != nil {
			t.Fatalf("Unable to encode the original settings: %s", err)
		}
		t.Cleanup(func() {
			restored, err := c.UpdateAgentWithBodyWithResponse(context.Background(), agent.ID, "application/json", bytes.NewReader(original))
			if err != nil || restored.StatusCode() != 200 {
				t.Errorf("Unable to restore built-in agent %s: %v", name, err)
			}
		})
		return
	}
	t.Fatalf("The stack has no built-in agent named %q.", name)
}

// A built-in agent is adopted, pinned to a key and model, imported by its
// identifier, given a system prompt and unpinned, with no drift in between.
func TestAccBuiltInAgentResource(t *testing.T) {
	modelID, provider, keyName := testAccFirstModelWithKey(t)
	testAccRestoreBuiltInAgent(t, testAccBuiltInAgentName)
	const name = "archestra_built_in_agent.test"
	pinned := fmt.Sprintf(`
data "archestra_model" "test" {
  model_id     = %[1]q
  llm_provider = %[2]q
}

data "archestra_model_provider" "test" {
  name         = %[3]q
  llm_provider = data.archestra_model.test.llm_provider
}

resource "archestra_built_in_agent" "test" {
  name           = %[4]q
  model_id       = data.archestra_model.test.id
  llm_api_key_id = data.archestra_model_provider.test.id
}
`, modelID, provider, keyName, testAccBuiltInAgentName)
	unpinned := fmt.Sprintf(`
resource "archestra_built_in_agent" "test" {
  name          = %q
  system_prompt = "Write a title of at most five words."
}
`, testAccBuiltInAgentName)
	empty := plancheck.ExpectEmptyPlan()
	resource.Test(t, resource.TestCase{PreCheck: func() { testAccPreCheck(t) }, ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: pinned, Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttrSet(name, "id"),
			resource.TestCheckResourceAttrSet(name, "display_name"),
			resource.TestCheckResourceAttrSet(name, "system_prompt"),
			resource.TestCheckResourceAttrPair(name, "model_id", "data.archestra_model.test", "id"),
			resource.TestCheckResourceAttrPair(name, "llm_api_key_id", "data.archestra_model_provider.test", "id"),
		)},
		{Config: pinned, ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{empty}}},
		{ResourceName: name, ImportState: true, ImportStateId: testAccBuiltInAgentName, ImportStateVerify: true},
		{ResourceName: name, ImportState: true, ImportStateVerify: true},
		{Config: unpinned, Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(name, "system_prompt", "Write a title of at most five words."),
			resource.TestCheckNoResourceAttr(name, "model_id"),
			resource.TestCheckNoResourceAttr(name, "llm_api_key_id"),
		)},
		{Config: unpinned, ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{empty}}},
	}})
}

// Labels on a built-in agent, which carry the lock for objects managed as code.
func TestAccBuiltInAgentResourceLabels(t *testing.T) {
	if os.Getenv("TF_ACC") != "" && !testAccAPIVersionAtLeast(t, "1.6.0-rc.2") {
		t.Skip("Labels on built-in agents need API 1.6.0-rc.2 or later")
	}
	testAccRestoreBuiltInAgent(t, testAccBuiltInAgentName)
	const name = "archestra_built_in_agent.test"
	config := func(labels string) string {
		return fmt.Sprintf(`
resource "archestra_built_in_agent" "test" {
  name = %q
  %s
}
`, testAccBuiltInAgentName, labels)
	}
	labelled := config(`labels = [{ key = "tf-acc-built-in", value = "labelled" }]`)
	empty := plancheck.ExpectEmptyPlan()
	resource.Test(t, resource.TestCase{PreCheck: func() { testAccPreCheck(t) }, ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: labelled, Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(name, "labels.#", "1"),
			resource.TestCheckTypeSetElemNestedAttrs(name, "labels.*", map[string]string{"key": "tf-acc-built-in", "value": "labelled"}),
		)},
		{Config: labelled, ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{empty}}},
		{ResourceName: name, ImportState: true, ImportStateId: testAccBuiltInAgentName, ImportStateVerify: true},
		{Config: config(""), Check: resource.TestCheckNoResourceAttr(name, "labels.#")},
		{Config: config(""), ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{empty}}},
	}})
}

// An identifier no built-in agent has fails with the ones the organization has.
func TestAccBuiltInAgentResourceUnknownName(t *testing.T) {
	resource.Test(t, resource.TestCase{PreCheck: func() { testAccPreCheck(t) }, ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{
			Config:      `resource "archestra_built_in_agent" "test" { name = "tf-acc-no-such-built-in-agent" }`,
			ExpectError: regexp.MustCompile(`(?s)Built-In Agent Not Found.*` + testAccBuiltInAgentName),
		},
	}})
}

// An ordinary agent cannot be imported as a built-in one.
func TestAccBuiltInAgentResourceRejectsOrdinaryAgent(t *testing.T) {
	resource.Test(t, resource.TestCase{PreCheck: func() { testAccPreCheck(t) }, ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: `resource "archestra_agent" "ordinary" { name = "tf-acc-not-built-in" }`},
		{
			Config: `
resource "archestra_agent" "ordinary" { name = "tf-acc-not-built-in" }

import {
  to = archestra_built_in_agent.test
  id = archestra_agent.ordinary.id
}

resource "archestra_built_in_agent" "test" { name = "tf-acc-not-built-in" }
`,
			ExpectError: regexp.MustCompile(`Not a Built-In Agent`),
		},
	}})
}
