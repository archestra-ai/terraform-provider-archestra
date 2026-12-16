package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// builtInAgentPolicyServer serves one built-in agent and its permission
// policy. It stores the grants it is sent, as the platform does.
type builtInAgentPolicyServer struct {
	mu       sync.Mutex
	revision int64
	grants   []permissionGrantWire
	writes   int
}

func (s *builtInAgentPolicyServer) policy() map[string]any {
	return map[string]any{"resource": "agent", "scope": testBuiltInAgentID, "revision": s.revision, "ownerId": nil, "grants": s.grants, "effectiveActions": []string{"read", "update"}}
}

func (s *builtInAgentPolicyServer) grant(subjectType, subjectID string, actions ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	grant := permissionGrantWire{Actions: actions}
	grant.Subject.Type, grant.Subject.ID = subjectType, subjectID
	s.grants = append(s.grants, grant)
	s.revision++
}

func (s *builtInAgentPolicyServer) start(t *testing.T) {
	t.Helper()
	agent := fmt.Sprintf(`{"id":%q,"name":"SRE","agentType":"agent","builtInAgentConfig":{"name":"sre-agent"},"labels":[]}`, testBuiltInAgentID)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/health":
			fmt.Fprint(w, `{"version":"1.5.0"}`)
		case r.Method == "GET" && r.URL.Path == "/api/agents":
			fmt.Fprintf(w, `{"data":[%s],"pagination":{"hasNext":false}}`, agent)
		case r.URL.Path == "/api/agents/"+testBuiltInAgentID && (r.Method == "GET" || r.Method == "PUT"):
			fmt.Fprint(w, agent)
		case r.URL.Path == "/api/resource-permissions/agent/"+testBuiltInAgentID && r.Method == "GET":
			_ = json.NewEncoder(w).Encode(s.policy())
		case r.URL.Path == "/api/resource-permissions/agent/"+testBuiltInAgentID && r.Method == "PUT":
			var body struct {
				Revision int64                 `json:"revision"`
				Grants   []permissionGrantWire `json:"grants"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Revision != s.revision {
				w.WriteHeader(http.StatusConflict)
				fmt.Fprint(w, `{"error":{"message":"conflict"}}`)
				return
			}
			s.writes++
			s.grants, s.revision = body.Grants, s.revision+1
			_ = json.NewEncoder(w).Encode(s.policy())
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	t.Setenv("ARCHESTRA_BASE_URL", server.URL)
	t.Setenv("ARCHESTRA_API_KEY", "test")
}

// subjects lists the stored grants as type:id=actions, sorted by the caller.
func (s *builtInAgentPolicyServer) subjects() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	parts := make([]string, 0, len(s.grants))
	for _, grant := range s.grants {
		parts = append(parts, grant.Subject.Type+":"+grant.Subject.ID+"="+strings.Join(grant.Actions, ","))
	}
	return strings.Join(parts, " ")
}

func TestBuiltInAgentPermissions(t *testing.T) {
	server := &builtInAgentPolicyServer{revision: 1}
	server.start(t)
	withGrant := `
resource "archestra_built_in_agent" "test" {
  name = "sre-agent"
  permissions = [{
    subject_type = "role"
    subject_id   = "infra_terraform_reader"
    actions      = ["read"]
  }]
}
`
	withoutGrant := `
resource "archestra_built_in_agent" "test" {
  name = "sre-agent"
}
`
	expectStored := func(want string) resource.TestCheckFunc {
		return func(_ *terraform.State) error {
			if got := server.subjects(); got != want {
				return fmt.Errorf("stored grants = %q, want %q", got, want)
			}
			return nil
		}
	}
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		// Adopting the agent writes the configured grant.
		{Config: withGrant, Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr("archestra_built_in_agent.test", "permissions.#", "1"),
			resource.TestCheckResourceAttr("archestra_built_in_agent.test", "permissions.0.subject_id", "infra_terraform_reader"),
			expectStored("role:infra_terraform_reader=read"),
		)},
		// Reading the grants back is not a change.
		{Config: withGrant, ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}},
		// Omitting the attribute leaves the grants alone.
		{Config: withoutGrant, ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}, Check: expectStored("role:infra_terraform_reader=read")},
		// A grant added in the app is removed by the next apply.
		{
			PreConfig: func() { server.grant("team", "sre", "read", "use") },
			Config:    withGrant,
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction("archestra_built_in_agent.test", plancheck.ResourceActionUpdate),
			}},
			Check: expectStored("role:infra_terraform_reader=read"),
		},
	}})
	if server.writes != 2 {
		t.Fatalf("policy writes = %d, want 2", server.writes)
	}
}
