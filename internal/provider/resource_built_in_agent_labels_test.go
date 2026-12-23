package provider

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const testBuiltInAgentID = "11111111-1111-4111-8111-111111111111"

// builtInAgentLabelServer answers an agent update with the labels the release
// would store: the ones sent, or none on a release that ignores them. It
// records the last request body.
func builtInAgentLabelServer(t *testing.T, storesLabels bool, sent *map[string]json.RawMessage) *client.ClientWithResponses {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*sent = map[string]json.RawMessage{}
		if err := json.Unmarshal(body, sent); err != nil {
			t.Errorf("request body is not an object: %s", body)
		}
		labels := json.RawMessage(`[]`)
		if stored, ok := (*sent)["labels"]; ok && storesLabels {
			labels = stored
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"id":%q,"name":"Chat Title Generation Subagent","agentType":"agent","builtInAgentConfig":{"name":"chat-title-generation-subagent"},"labels":%s}`, testBuiltInAgentID, labels)
	}))
	t.Cleanup(server.Close)
	c, err := client.NewClientWithResponses(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestBuiltInAgentLabels(t *testing.T) {
	const id = testBuiltInAgentID
	managed := []AgentLabelModel{{Key: types.StringValue("managed-by"), Value: types.StringValue("terraform")}}
	labelPatch := map[string]any{"labels": []any{map[string]any{"key": "managed-by", "value": "terraform"}}}

	t.Run("stored labels reach state", func(t *testing.T) {
		var sent map[string]json.RawMessage
		r := BuiltInAgentResource{client: builtInAgentLabelServer(t, true, &sent)}
		data := BuiltInAgentResourceModel{Labels: managed}
		var diags diag.Diagnostics
		r.save(t.Context(), uuid.MustParse(id), labelPatch, &data, &diags)
		if diags.HasError() {
			t.Fatal(diags)
		}
		if !sameAgentLabels(data.Labels, managed) || data.Name.ValueString() != "chat-title-generation-subagent" {
			t.Fatalf("state = %+v", data)
		}
	})

	t.Run("a release that drops labels is an error", func(t *testing.T) {
		var sent map[string]json.RawMessage
		r := BuiltInAgentResource{client: builtInAgentLabelServer(t, false, &sent)}
		data := BuiltInAgentResourceModel{Labels: managed}
		var diags diag.Diagnostics
		r.save(t.Context(), uuid.MustParse(id), labelPatch, &data, &diags)
		if !diags.HasError() || diags.Errors()[0].Summary() != "Labels not supported on a built-in agent" {
			t.Fatalf("dropped labels were accepted: %v", diags)
		}
	})

	t.Run("no labels are sent as an empty list and accepted by any release", func(t *testing.T) {
		for _, storesLabels := range []bool{true, false} {
			var sent map[string]json.RawMessage
			r := BuiltInAgentResource{client: builtInAgentLabelServer(t, storesLabels, &sent)}
			var data BuiltInAgentResourceModel
			var diags diag.Diagnostics
			r.save(t.Context(), uuid.MustParse(id), map[string]any{"labels": nil, "modelId": nil}, &data, &diags)
			if diags.HasError() {
				t.Fatal(diags)
			}
			if string(sent["labels"]) != "[]" || string(sent["modelId"]) != "null" {
				t.Fatalf("sent labels=%s modelId=%s", sent["labels"], sent["modelId"])
			}
			if data.Labels != nil {
				t.Fatalf("labels = %+v", data.Labels)
			}
		}
	})

	t.Run("a patch without labels does not check them", func(t *testing.T) {
		var sent map[string]json.RawMessage
		r := BuiltInAgentResource{client: builtInAgentLabelServer(t, false, &sent)}
		data := BuiltInAgentResourceModel{Labels: managed}
		var diags diag.Diagnostics
		r.save(t.Context(), uuid.MustParse(id), map[string]any{"systemPrompt": "Short titles."}, &data, &diags)
		if diags.HasError() {
			t.Fatal(diags)
		}
		if _, ok := sent["labels"]; ok {
			t.Fatal("labels were sent with an unrelated change")
		}
	})
}
