package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// The first release that stores labels on roles, schedules, credentials and
// Slack agent bots.
const iacLabelsMinimumAPIVersion = "1.6.0-rc.8"

const iacLabelsFixtureID = "33333333-3333-4333-8333-333333333333"

// fakeLabelledAPI stores one object. A release without label support ignores
// the labels it is sent and returns none.
type fakeLabelledAPI struct {
	mu           sync.Mutex
	object       map[string]any
	storesLabels bool
	sent         []any
}

func (f *fakeLabelledAPI) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	if req.URL.Path == "/health" {
		fmt.Fprint(w, `{"version":"1.6.0"}`)
		return
	}
	switch req.Method {
	case http.MethodPost, http.MethodPut, http.MethodPatch:
		var body map[string]any
		_ = json.NewDecoder(req.Body).Decode(&body)
		if f.object == nil {
			f.object = map[string]any{
				"id": iacLabelsFixtureID, "agentId": slackBotTestAgentID, "role": "fixture",
				"organizationId": iacLabelsFixtureID, "predefined": false, "actorUserId": "user",
				"createdAt": "2026-01-01T00:00:00Z", "projectId": iacLabelsFixtureID, "description": nil,
				"organizationConfigured": false, "personalConfigured": false, "builtIn": false, "kind": "secret",
				"connected": false, "installed": true,
			}
			if f.storesLabels {
				f.object["labels"] = []any{}
			}
		}
		if labels, ok := body["labels"]; ok {
			f.sent = append(f.sent, labels)
			if !f.storesLabels {
				delete(body, "labels")
			}
		}
		for key, value := range body {
			f.object[key] = value
		}
	case http.MethodDelete:
		f.object = nil
		fmt.Fprint(w, `{"success":true}`)
		return
	}
	if f.object == nil {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"error":{"message":"not found"}}`)
		return
	}
	switch {
	case strings.HasPrefix(req.URL.Path, "/api/resource-permissions"):
		target := strings.Split(strings.TrimPrefix(req.URL.Path, "/api/resource-permissions/"), "/")
		_ = json.NewEncoder(w).Encode(map[string]any{"resource": target[0], "scope": target[1], "revision": 1, "grants": []any{}})
	case req.Method == http.MethodGet && req.URL.Path == "/api/credentials":
		_ = json.NewEncoder(w).Encode([]any{f.object})
	case req.Method == http.MethodGet && strings.HasPrefix(req.URL.Path, "/api/chatops"):
		_ = json.NewEncoder(w).Encode(map[string]any{"bots": []any{f.object}})
	default:
		_ = json.NewEncoder(w).Encode(f.object)
	}
}

func (f *fakeLabelledAPI) lastLabels() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.sent) == 0 {
		return "never sent"
	}
	encoded, _ := json.Marshal(f.sent[len(f.sent)-1])
	return string(encoded)
}

// iacLabelledResources are the resources under test, each with the
// configuration it needs besides labels.
var iacLabelledResources = map[string]string{ //nolint:gosec // G101 false positive: resource configurations with a made-up bot token.
	"archestra_role": `
  name       = "Labelled"
  permission = { agent = ["read"] }`,
	"archestra_schedule": `
  name             = "Labelled"
  agent_id         = "` + slackBotTestAgentID + `"
  message_template = "Run."
  cron_expression  = "0 9 * * *"
  timezone         = "UTC"`,
	"archestra_credential": `
  key  = "labelled"
  name = "Labelled"`,
	"archestra_chatops_slack_agent_bot": `
  agent_id        = "` + slackBotTestAgentID + `"
  enabled         = false
  app_id          = "ALABELLED"
  connection_mode = "webhook"
  bot_token       = "xoxb-fixture"`,
}

const iacManagedLabelConfig = `
  labels = [{ key = "managed-by", value = "terraform" }]`

// Labels are created, read back without a diff, imported and cleared, and a
// release that drops them says so.
func TestIacLabels(t *testing.T) {
	for typeName, attributes := range iacLabelledResources {
		config := func(url, labels string) string {
			return fmt.Sprintf(`provider "archestra" {
  base_url = %q
  api_key  = "fixture-key"
}
resource %q "test" {%s%s
}`, url, typeName, attributes, labels)
		}
		name := typeName + ".test"

		t.Run(typeName, func(t *testing.T) {
			api := &fakeLabelledAPI{storesLabels: true}
			server := httptest.NewServer(api)
			defer server.Close()
			sent := func(want string) resource.TestCheckFunc {
				return resource.TestCheckResourceAttrWith(name, "id", func(string) error {
					if got := api.lastLabels(); got != want {
						return fmt.Errorf("sent labels %s, want %s", got, want)
					}
					return nil
				})
			}
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config: config(server.URL, iacManagedLabelConfig),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckTypeSetElemNestedAttrs(name, "labels.*", map[string]string{"key": "managed-by", "value": "terraform"}),
							sent(`[{"key":"managed-by","value":"terraform"}]`),
						),
					},
					{
						Config:           config(server.URL, iacManagedLabelConfig),
						ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
					},
					{
						Config: config(server.URL, ""),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckNoResourceAttr(name, "labels.#"),
							sent(`[]`),
						),
					},
				},
			})
		})

		t.Run(typeName+" on a release without labels", func(t *testing.T) {
			server := httptest.NewServer(&fakeLabelledAPI{})
			defer server.Close()
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{Config: config(server.URL, "")},
					{Config: config(server.URL, iacManagedLabelConfig), ExpectError: regexp.MustCompile(`Labels not supported on a`)},
				},
			})
		})
	}
}

func TestSameAgentLabels(t *testing.T) {
	label := func(key, value string) AgentLabelModel {
		return AgentLabelModel{Key: types.StringValue(key), Value: types.StringValue(value)}
	}
	if !sameAgentLabels([]AgentLabelModel{label("a", "1"), label("b", "2")}, []AgentLabelModel{label("b", "2"), label("a", "1")}) {
		t.Fatal("order must not matter")
	}
	if sameAgentLabels([]AgentLabelModel{label("a", "1")}, []AgentLabelModel{label("a", "2")}) {
		t.Fatal("values must match")
	}
}

func TestLabelsFromBodyRejectsInvalidJSON(t *testing.T) {
	var diags diag.Diagnostics
	labelsFromBody(nil, []byte("not json"), &diags)
	if !diags.HasError() {
		t.Fatal("invalid JSON was accepted")
	}
}

// Against a real backend: labels are set, stay without a diff, import and clear.
func TestAccIacLabels(t *testing.T) {
	if os.Getenv("TF_ACC") != "" && !testAccAPIVersionAtLeast(t, iacLabelsMinimumAPIVersion) {
		t.Skipf("labels on these objects need Archestra %s or later", iacLabelsMinimumAPIVersion)
	}
	suffix := strings.ToLower(acctest.RandString(8))
	config := func(labels string) string {
		return fmt.Sprintf(`
resource "archestra_agent" "test" {
  name = "tf-acc-labels-%[1]s"
}
resource "archestra_role" "test" {
  name       = "tf-acc-labels-%[1]s"
  permission = { agent = ["read"] }%[2]s
}
resource "archestra_schedule" "test" {
  name             = "tf-acc-labels-%[1]s"
  agent_id         = archestra_agent.test.id
  message_template = "Run."
  cron_expression  = "0 9 1 1 *"
  timezone         = "UTC"%[2]s
}
resource "archestra_credential" "test" {
  key  = "tf-acc-labels-%[1]s"
  name = "tf-acc-labels-%[1]s"%[2]s
}
resource "archestra_chatops_slack_agent_bot" "test" {
  agent_id        = archestra_agent.test.id
  enabled         = false
  app_id          = "ALBL%[3]s"
  connection_mode = "webhook"
  bot_token       = "xoxb-tf-acc-not-a-real-token"
  signing_secret  = "tf-acc-signing-secret"%[2]s
}
`, suffix, labels, strings.ToUpper(suffix))
	}
	var labelled, cleared []resource.TestCheckFunc
	steps := []resource.TestStep{
		{Config: config(iacManagedLabelConfig)},
		{Config: config(iacManagedLabelConfig), PlanOnly: true},
	}
	ignored := map[string][]string{
		"archestra_role":                    {"updated_at"},
		"archestra_schedule":                {"last_executed_at"},
		"archestra_chatops_slack_agent_bot": {"bot_token", "signing_secret"},
	}
	for typeName := range iacLabelledResources {
		name := typeName + ".test"
		labelled = append(labelled, resource.TestCheckTypeSetElemNestedAttrs(name, "labels.*", map[string]string{"key": "managed-by", "value": "terraform"}))
		cleared = append(cleared, resource.TestCheckNoResourceAttr(name, "labels.#"))
		steps = append(steps, resource.TestStep{
			ResourceName: name, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: ignored[typeName],
		})
	}
	steps[0].Check = resource.ComposeAggregateTestCheckFunc(labelled...)
	steps = append(steps, resource.TestStep{Config: config(""), Check: resource.ComposeAggregateTestCheckFunc(cleared...)})
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccRequireEnterprise(t)
			testAccRequireAgentRuntimeEnabled(t)
		},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}
