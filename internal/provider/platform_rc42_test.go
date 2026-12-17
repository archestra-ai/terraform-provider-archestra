package provider

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func TestModelSupportedReasoningEfforts(t *testing.T) {
	var ds diag.Diagnostics
	data := LlmModelResourceModel{}
	flattenCurrentModelFields(t.Context(), &data, json.RawMessage(`{"supportedReasoningEfforts":["low","medium","high"]}`), &ds)
	if ds.HasError() || len(data.SupportedReasoningEfforts.Elements()) != 3 {
		t.Fatal("missing reasoning efforts", data.SupportedReasoningEfforts, ds)
	}
	// Older releases omit the field; it must not keep a stale value.
	flattenCurrentModelFields(t.Context(), &data, json.RawMessage(`{}`), &ds)
	if ds.HasError() || !data.SupportedReasoningEfforts.IsNull() {
		t.Fatal("stale reasoning efforts", data.SupportedReasoningEfforts, ds)
	}
}

func TestModelDefaultReasoningEffortLevels(t *testing.T) {
	var ds diag.Diagnostics
	data := LlmModelResourceModel{}
	flattenCurrentModelFields(t.Context(), &data, json.RawMessage(`{"defaultReasoningEffortLevels":["low","medium","high","max"]}`), &ds)
	if ds.HasError() || len(data.DefaultReasoningEffortLevels.Elements()) != 4 {
		t.Fatal("missing default reasoning effort levels", data.DefaultReasoningEffortLevels, ds)
	}
	flattenCurrentModelFields(t.Context(), &data, json.RawMessage(`{}`), &ds)
	if ds.HasError() || !data.DefaultReasoningEffortLevels.IsNull() {
		t.Fatal("stale default reasoning effort levels", data.DefaultReasoningEffortLevels, ds)
	}
}
