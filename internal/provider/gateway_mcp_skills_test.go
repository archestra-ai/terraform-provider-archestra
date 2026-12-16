package provider

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func TestGatewayMcpSkillsRoundTripAndPersistenceCheck(t *testing.T) {
	ctx := context.Background()
	server := uuid.MustParse("33333333-3333-4333-8333-333333333333")
	var diags diag.Diagnostics
	requested := []gatewayMcpSkillWire{{McpServerId: server, Uri: "skill://review/SKILL.md"}}
	set := gatewayMcpSkillsSet(ctx, requested, &diags)
	back := gatewayMcpSkillsRequest(ctx, set, &diags)
	if diags.HasError() || len(back) != 1 || back[0] != requested[0] {
		t.Fatalf("round trip lost the selection: %v %v", back, diags)
	}
	persisted := []map[string]any{{"mcpServerId": server.String(), "uri": "skill://review/SKILL.md", "name": nil, "published": false}}
	if !sameGatewayMcpSkills(requested, persisted) {
		t.Fatal("a persisted selection with display metadata must match")
	}
	if sameGatewayMcpSkills(requested, []map[string]any{}) {
		t.Fatal("a release that ignores mcpSkills must fail the persistence check")
	}
	if !sameGatewayMcpSkills(nil, nil) {
		t.Fatal("an empty request must match an empty response")
	}
}
