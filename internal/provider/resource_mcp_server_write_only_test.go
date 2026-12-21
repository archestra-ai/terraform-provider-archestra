package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func stringMap(values map[string]string) types.Map {
	elements := map[string]attr.Value{}
	for key, value := range values {
		elements[key] = types.StringValue(value)
	}
	return types.MapValueMust(types.StringType, elements)
}

func TestMCPServerEnvironmentWriteOnlySchema(t *testing.T) {
	var resp fwresource.SchemaResponse
	(&MCPServerResource{}).Schema(context.Background(), fwresource.SchemaRequest{}, &resp)
	values, ok := resp.Schema.Attributes["environment_values_wo"].(schema.MapAttribute)
	if !ok || !values.WriteOnly || !values.Sensitive {
		t.Fatalf("environment_values_wo must be a write-only, sensitive map: %#v", resp.Schema.Attributes["environment_values_wo"])
	}
	version, ok := resp.Schema.Attributes["environment_values_wo_version"].(schema.StringAttribute)
	if !ok || version.WriteOnly || len(version.PlanModifiers) == 0 {
		t.Fatalf("environment_values_wo_version must be a stored string that replaces the server")
	}
}

// An install sends environment_values and environment_values_wo together.
func TestMCPServerEnvironmentMergesWriteOnlyValues(t *testing.T) {
	var diags diag.Diagnostics
	got := mcpServerEnvironment(context.Background(),
		stringMap(map[string]string{"SLACK_TEAM_ID": "T1"}),
		stringMap(map[string]string{"SLACK_BOT_TOKEN": "xoxb-1"}),
		&diags)
	if diags.HasError() || len(got) != 2 || got["SLACK_TEAM_ID"] != "T1" || got["SLACK_BOT_TOKEN"] != "xoxb-1" {
		t.Fatalf("got %v, %v", got, diags)
	}
	if got := mcpServerEnvironment(context.Background(), types.MapNull(types.StringType), types.MapNull(types.StringType), &diags); len(got) != 0 {
		t.Fatalf("got %v, want nothing", got)
	}
}
