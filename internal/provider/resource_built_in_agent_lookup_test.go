package provider

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// The lookup asks for built-in agents only, so it never pages through an
// organization's ordinary agents.
func TestBuiltInAgentLookupListsOnlyBuiltInAgents(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		requests++
		query := req.URL.Query()
		if req.URL.Path != "/api/agents" || query.Get("scope") != "built_in" || query.Get("includeBuiltIn") != "" {
			t.Errorf("request %s?%s", req.URL.Path, req.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"data":[{"id":%q,"builtInAgentConfig":{"name":"chat-title-generation-subagent"}}],"pagination":{"hasNext":false}}`, testBuiltInAgentID)
	}))
	defer server.Close()
	api, err := client.NewClientWithResponses(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	r := BuiltInAgentResource{client: api}

	var diags diag.Diagnostics
	if id := r.idByName(t.Context(), "chat-title-generation-subagent", &diags); diags.HasError() || id.String() != testBuiltInAgentID {
		t.Fatalf("id %s, diags %v", id, diags)
	}
	r.idByName(t.Context(), "no-such-agent", &diags)
	if !diags.HasError() || diags.Errors()[0].Summary() != "Built-In Agent Not Found" || requests != 2 {
		t.Fatalf("unknown name: %d requests, diags %v", requests, diags)
	}
}
