package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &ToolsDataSource{}

func NewToolsDataSource() datasource.DataSource {
	return &ToolsDataSource{}
}

// ToolsDataSource maps many tool names to IDs in one or two calls, where
// `archestra_tool` makes one call per name.
type ToolsDataSource struct {
	client *client.ClientWithResponses
}

type ToolsDataSourceModel struct {
	NamePrefix   types.String `tfsdk:"name_prefix"`
	CatalogID    types.String `tfsdk:"catalog_id"`
	ToolIDByName types.Map    `tfsdk:"tool_id_by_name"`
}

// builtinCatalogID is the virtual registry entry of the built-in tools.
const builtinCatalogID = "00000000-0000-4000-8000-000000000001"

func (d *ToolsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tools"
}

func (d *ToolsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists tools as a map from name to ID: those whose names start with `name_prefix`, such as the built-in `archestra__` tools, " +
			"or those of one registry entry (`catalog_id`). Set at least one of the two.",
		Attributes: map[string]schema.Attribute{
			"name_prefix": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Prefix the tool names start with, e.g. `archestra__`.",
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"catalog_id": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "ID of the MCP registry entry whose tools to list.",
				Validators:          []validator.String{stringvalidator.RegexMatches(canonicalUUIDRegexp, "Use a lowercase canonical UUID.")},
			},
			"tool_id_by_name": schema.MapAttribute{
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Tool UUID by full tool name. A name that several tools share is left out.",
			},
		},
	}
}

func (d *ToolsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	apiClient, ok := req.ProviderData.(*client.ClientWithResponses)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", fmt.Sprintf("Expected *client.ClientWithResponses, got: %T", req.ProviderData))
		return
	}
	d.client = apiClient
}

// Read uses the registry's tool listings, which carry only IDs and names: the
// tools-with-assignments listing also returns every tool's agent assignments,
// which for widely assigned built-in tools is too large to read in time.
func (d *ToolsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data ToolsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	prefix, catalogID := data.NamePrefix.ValueString(), data.CatalogID.ValueString()
	if prefix == "" && catalogID == "" {
		resp.Diagnostics.AddError("Missing Lookup", "Set at least one of name_prefix and catalog_id.")
		return
	}

	var tools []toolLookup
	if catalogID != "" {
		tools = d.catalogTools(ctx, catalogID, &resp.Diagnostics)
	} else {
		// Every registry entry the caller can see, and the built-in tools,
		// which belong to no listed entry.
		tools = append(d.visibleCatalogTools(ctx, &resp.Diagnostics), d.catalogTools(ctx, builtinCatalogID, &resp.Diagnostics)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	byName, diags := toolIDsWithPrefix(tools, prefix)
	resp.Diagnostics.Append(diags...)
	data.ToolIDByName = byName
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (d *ToolsDataSource) catalogTools(ctx context.Context, catalogID string, diags *diag.Diagnostics) []toolLookup {
	id, err := uuid.Parse(catalogID)
	if err != nil {
		diags.AddError("Invalid Catalog ID", err.Error())
		return nil
	}
	view := client.GetInternalMcpCatalogToolsParamsViewPicker
	listing, err := d.client.GetInternalMcpCatalogToolsWithResponse(ctx, id, &client.GetInternalMcpCatalogToolsParams{View: &view})
	if err != nil {
		diags.AddError("API Error", fmt.Sprintf("Unable to list the registry entry's tools: %s", err))
		return nil
	}
	if listing.StatusCode() != 200 {
		diags.AddError("Unexpected API Response", fmt.Sprintf("Listing registry entry %s's tools: expected 200 OK, got status %d", catalogID, listing.StatusCode()))
		return nil
	}
	var tools []toolLookup
	if err := json.Unmarshal(listing.Body, &tools); err != nil {
		diags.AddError("Unexpected API Response", "Unexpected registry tool listing: "+err.Error())
		return nil
	}
	return tools
}

func (d *ToolsDataSource) visibleCatalogTools(ctx context.Context, diags *diag.Diagnostics) []toolLookup {
	listing, err := d.client.GetInternalMcpCatalogToolsBatchWithResponse(ctx)
	if err != nil {
		diags.AddError("API Error", fmt.Sprintf("Unable to list tools: %s", err))
		return nil
	}
	if listing.JSON200 == nil {
		diags.AddError("Unexpected API Response", fmt.Sprintf("Listing tools: expected 200 OK, got status %d", listing.StatusCode()))
		return nil
	}
	tools := make([]toolLookup, 0, len(*listing.JSON200))
	for _, tool := range *listing.JSON200 {
		tools = append(tools, toolLookup{ID: tool.Id, Name: tool.Name})
	}
	return tools
}

// toolIDsWithPrefix keeps the tools whose names start with prefix (all of
// them for an empty prefix) and leaves out names several tools share, so a
// name never maps to the wrong tool.
func toolIDsWithPrefix(tools []toolLookup, prefix string) (types.Map, diag.Diagnostics) {
	var diags diag.Diagnostics
	ids := map[string]string{}
	shared := map[string]bool{}
	for _, tool := range tools {
		if !strings.HasPrefix(tool.Name, prefix) {
			continue
		}
		if existing, seen := ids[tool.Name]; seen && existing != tool.ID {
			shared[tool.Name] = true
			continue
		}
		ids[tool.Name] = tool.ID
	}
	entries := make(map[string]attr.Value, len(ids))
	for name, id := range ids {
		if shared[name] {
			diags.AddWarning("Duplicate tool name", fmt.Sprintf("Several tools are named %q, so it is left out of `tool_id_by_name`; look it up with `archestra_tool` and `mcp_server_id`.", name))
			continue
		}
		entries[name] = types.StringValue(id)
	}
	out, d := types.MapValue(types.StringType, entries)
	diags.Append(d...)
	return out, diags
}
