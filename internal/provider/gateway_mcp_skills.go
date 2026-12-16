package provider

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// gatewayMcpSkillWire matches the request item of PUT /api/agents/{id}/skills.
type gatewayMcpSkillWire = struct {
	// McpServerId The MCP installation serving the skill
	McpServerId openapi_types.UUID `json:"mcpServerId"`

	// Uri The upstream server's URI of the skill's SKILL.md
	Uri string `json:"uri"`
}

type gatewayMcpSkillModel struct {
	McpServerID types.String `tfsdk:"mcp_server_id"`
	URI         types.String `tfsdk:"uri"`
}

var gatewayMcpSkillObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{"mcp_server_id": types.StringType, "uri": types.StringType}}

func gatewayMcpSkillsAttribute() schema.SetNestedAttribute {
	return schema.SetNestedAttribute{
		Optional:            true,
		Computed:            true,
		MarkdownDescription: "Skills of upstream MCP servers that this gateway republishes; automatic mode never includes them. Omit to preserve the current selection, or set an empty set to stop republishing.",
		PlanModifiers:       []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
		Validators:          []validator.Set{setvalidator.SizeAtMost(1000)},
		NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"mcp_server_id": schema.StringAttribute{Required: true, MarkdownDescription: "MCP server installation that serves the skill.", Validators: []validator.String{stringvalidator.RegexMatches(canonicalUUIDRegexp, "Use a lowercase canonical MCP server UUID.")}},
			"uri":           schema.StringAttribute{Required: true, MarkdownDescription: "The upstream server's URI of the skill's `SKILL.md`.", Validators: []validator.String{stringvalidator.LengthBetween(1, 2048)}},
		}},
	}
}

// gatewayMcpSkillsFromResponse reads the selection from a GET or PUT
// response item list, whose generated item types differ.
func gatewayMcpSkillsFromResponse(items any, diags *diag.Diagnostics) []gatewayMcpSkillWire {
	encoded, err := json.Marshal(items)
	var out []gatewayMcpSkillWire
	if err == nil {
		err = json.Unmarshal(encoded, &out)
	}
	if err != nil {
		diags.AddError("Invalid MCP Skills Response", "Unable to decode the gateway's upstream MCP skills.")
	}
	return out
}

func gatewayMcpSkillsSet(ctx context.Context, items []gatewayMcpSkillWire, diags *diag.Diagnostics) types.Set {
	models := make([]gatewayMcpSkillModel, 0, len(items))
	for _, item := range items {
		models = append(models, gatewayMcpSkillModel{McpServerID: types.StringValue(item.McpServerId.String()), URI: types.StringValue(item.Uri)})
	}
	set, d := types.SetValueFrom(ctx, gatewayMcpSkillObjectType, models)
	diags.Append(d...)
	return set
}

func gatewayMcpSkillsRequest(ctx context.Context, set types.Set, diags *diag.Diagnostics) []gatewayMcpSkillWire {
	var models []gatewayMcpSkillModel
	diags.Append(set.ElementsAs(ctx, &models, false)...)
	out := make([]gatewayMcpSkillWire, 0, len(models))
	for _, model := range models {
		id, err := uuid.Parse(model.McpServerID.ValueString())
		if err != nil {
			diags.AddError("Invalid MCP Server ID", err.Error())
			return nil
		}
		out = append(out, gatewayMcpSkillWire{McpServerId: id, Uri: model.URI.ValueString()})
	}
	return out
}

func sameGatewayMcpSkills(requested []gatewayMcpSkillWire, persisted any) bool {
	var diags diag.Diagnostics
	actual := gatewayMcpSkillsFromResponse(persisted, &diags)
	if diags.HasError() || len(actual) != len(requested) {
		return false
	}
	seen := make(map[gatewayMcpSkillWire]bool, len(actual))
	for _, item := range actual {
		seen[item] = true
	}
	for _, item := range requested {
		if !seen[item] {
			return false
		}
	}
	return true
}
