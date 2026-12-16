package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccGatewayInlineMcpSkills(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-mcp-skills")
	config := func(skills string) string {
		return fmt.Sprintf(`
resource "archestra_mcp_gateway" "test" {
 name=%q
 skills=%s
}
`, name, skills)
	}
	managed := config(`{mode="manual",ids=[],excluded_ids=[],mcp_skills=[]}`)
	omitted := config(`{mode="manual",ids=[],excluded_ids=[]}`)
	const gateway = "archestra_mcp_gateway.test"
	resource.Test(t, resource.TestCase{PreCheck: func() { testAccPreCheck(t) }, ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: managed, Check: resource.TestCheckResourceAttr(gateway, "skills.mcp_skills.#", "0")},
		{Config: managed, PlanOnly: true},
		{Config: omitted, PlanOnly: true},
		{Config: omitted, Check: resource.TestCheckResourceAttr(gateway, "skills.mcp_skills.#", "0")},
	}})
}
