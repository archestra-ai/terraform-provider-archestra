package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const slackBotTestAgentID = "22222222-2222-4222-8222-222222222222"

// fakeSlackBotAPI holds one agent's bot and records which secrets each save sent.
type fakeSlackBotAPI struct {
	mu    sync.Mutex
	bot   map[string]any
	sends []map[string]any
}

func (f *fakeSlackBotAPI) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	item := "/api/chatops/config/slack/agents/" + slackBotTestAgentID
	switch {
	case req.URL.Path == "/health":
		fmt.Fprint(w, `{"version":"1.6.0"}`)
	case req.Method == http.MethodGet && req.URL.Path == "/api/chatops/config/slack/agents":
		bots := []any{}
		if f.bot != nil {
			bots = append(bots, map[string]any{
				"agentId":            slackBotTestAgentID,
				"appId":              f.bot["appId"],
				"connectionMode":     f.bot["connectionMode"],
				"enabled":            f.bot["enabled"],
				"connected":          false,
				"installed":          f.bot["botToken"] != nil,
				"needsAppLevelToken": f.bot["connectionMode"] == "socket" && f.bot["appLevelToken"] == nil,
			})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"bots": bots})
	case req.Method == http.MethodPut && req.URL.Path == item:
		var body map[string]any
		_ = json.NewDecoder(req.Body).Decode(&body)
		if f.bot == nil {
			f.bot = map[string]any{}
		}
		sent := map[string]any{}
		for key, value := range body {
			f.bot[key] = value
			if key == "botToken" || key == "appLevelToken" || key == "signingSecret" {
				sent[key] = value
			}
		}
		f.sends = append(f.sends, sent)
		fmt.Fprint(w, `{}`)
	case req.Method == http.MethodDelete && req.URL.Path == item:
		f.bot = nil
		fmt.Fprint(w, `{}`)
	default:
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"error":{"message":"unexpected request"}}`)
	}
}

// lastSend is the secrets the latest save sent.
func (f *fakeSlackBotAPI) lastSend() map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.sends) == 0 {
		return nil
	}
	return f.sends[len(f.sends)-1]
}

// A bot configured without the write-only attributes still plans and applies.
func TestChatOpsSlackAgentBotWithoutWriteOnlySecrets(t *testing.T) {
	api := &fakeSlackBotAPI{}
	server := httptest.NewServer(api)
	defer server.Close()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`provider "archestra" {
  base_url = %q
  api_key  = "fixture-key"
}
resource "archestra_chatops_slack_agent_bot" "test" {
  agent_id        = %q
  enabled         = false
  app_id          = "ATFPLAIN"
  connection_mode = "socket"
  bot_token       = "xoxb-plain"
  app_level_token = "xapp-plain"
}`, server.URL, slackBotTestAgentID),
			ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue("archestra_chatops_slack_agent_bot.test", tfjsonpath.New("secrets_wo_version"), knownvalue.Null()),
			},
		}},
	})
}

func slackBotWriteOnlyConfig(url, botToken, appToken, version string) string {
	return fmt.Sprintf(`provider "archestra" {
  base_url = %q
  api_key  = "fixture-key"
}
resource "archestra_chatops_slack_agent_bot" "test" {
  agent_id           = %q
  enabled            = false
  app_id             = "ATFWRITEONLY"
  connection_mode    = "socket"
  bot_token_wo       = %q
  app_level_token_wo = %q
  secrets_wo_version = %q
}`, url, slackBotTestAgentID, botToken, appToken, version)
}

// The write-only secrets never reach state. They are sent on create and when
// secrets_wo_version changes, and not on other saves.
func TestChatOpsSlackAgentBotWriteOnlySecrets(t *testing.T) {
	api := &fakeSlackBotAPI{}
	server := httptest.NewServer(api)
	defer server.Close()
	const name = "archestra_chatops_slack_agent_bot.test"
	noSecretsInState := []statecheck.StateCheck{
		statecheck.ExpectKnownValue(name, tfjsonpath.New("bot_token_wo"), knownvalue.Null()),
		statecheck.ExpectKnownValue(name, tfjsonpath.New("app_level_token_wo"), knownvalue.Null()),
		statecheck.ExpectKnownValue(name, tfjsonpath.New("bot_token"), knownvalue.Null()),
		statecheck.ExpectKnownValue(name, tfjsonpath.New("app_level_token"), knownvalue.Null()),
	}
	expectSent := func(want map[string]any) resource.TestCheckFunc {
		return func(_ *terraform.State) error {
			got := api.lastSend()
			if len(got) != len(want) {
				return fmt.Errorf("sent %v, want %v", got, want)
			}
			for key, value := range want {
				if got[key] != value {
					return fmt.Errorf("sent %v, want %v", got, want)
				}
			}
			return nil
		}
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:            slackBotWriteOnlyConfig(server.URL, "xoxb-one", "xapp-one", "1"),
				ConfigStateChecks: append(noSecretsInState, statecheck.ExpectKnownValue(name, tfjsonpath.New("secrets_wo_version"), knownvalue.StringExact("1"))),
				Check:             expectSent(map[string]any{"botToken": "xoxb-one", "appLevelToken": "xapp-one"}),
			},
			// A new value under the same version is not a change.
			{
				Config:           slackBotWriteOnlyConfig(server.URL, "xoxb-two", "xapp-two", "1"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			},
			// Rotate by changing the version.
			{
				Config:            slackBotWriteOnlyConfig(server.URL, "xoxb-two", "xapp-two", "2"),
				ConfigStateChecks: noSecretsInState,
				Check:             expectSent(map[string]any{"botToken": "xoxb-two", "appLevelToken": "xapp-two"}),
			},
			// A bot that lost its bot token is sent the secrets again.
			{
				PreConfig: func() {
					api.mu.Lock()
					delete(api.bot, "botToken")
					api.mu.Unlock()
				},
				Config: slackBotWriteOnlyConfig(server.URL, "xoxb-two", "xapp-two", "2"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
				}},
				Check: expectSent(map[string]any{"botToken": "xoxb-two", "appLevelToken": "xapp-two"}),
			},
		},
	})
}
