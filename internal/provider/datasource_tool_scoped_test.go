package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccToolDataSourceScoped(t *testing.T) {
	// This test validates that after MCP server installation, tools become available
	// and can be looked up using the archestra_tool data source.
	// The MCP server installation resource waits for tools to be ready before completing.
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccMCPServerToolDataSourceConfig(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"data.archestra_tool.test",
						tfjsonpath.New("id"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						"data.archestra_tool.test",
						tfjsonpath.New("name"),
						knownvalue.StringRegexp(regexp.MustCompile(`__list_directory$`)),
					),
				},
				// The installation's and the registry entry's listings map the
				// same name to the same ID.
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"data.archestra_mcp_server.test", "tool_id_by_name.test-mcp-server-for-tool-datasource__list_directory",
						"data.archestra_tool.test", "id",
					),
					resource.TestCheckResourceAttrPair(
						"data.archestra_tools.entry", "tool_id_by_name.test-mcp-server-for-tool-datasource__list_directory",
						"data.archestra_tool.test", "id",
					),
				),
			},
		},
	})
}

func testAccMCPServerToolDataSourceConfig() string {
	return `
# Create an MCP server in the registry
resource "archestra_mcp_registry_entry" "test" {
  name        = "test-mcp-server-for-tool-datasource"
  description = "MCP server for tool data source test"
  docs_url    = "https://github.com/modelcontextprotocol/servers"

  local_config = {
    command   = "npx"
    arguments = ["-y", "@modelcontextprotocol/server-filesystem", "/tmp"]
  }
}

# Install the MCP server (this now waits for tools to be available)
resource "archestra_mcp_server" "test" {
  name          = "test-tool-datasource-installation"
  catalog_id = archestra_mcp_registry_entry.test.id
}

# Look up a tool from the installed MCP server
# Tool names are prefixed with the server name, e.g., "servername__toolname"
data "archestra_tool" "test" {
  mcp_server_id = archestra_mcp_server.test.id
  name          = "${archestra_mcp_registry_entry.test.name}__list_directory"
}

# A personal installation's stored name carries its owner, so find it by
# its registry entry.
data "archestra_mcp_server" "test" {
  catalog_id = archestra_mcp_server.test.catalog_id
}

data "archestra_tools" "entry" {
  catalog_id = archestra_mcp_server.test.catalog_id
}
`
}
