package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAccCatalogCurrentEnvironmentAndClone(t *testing.T) {
	config := func(environment string) string {
		return fmt.Sprintf(`
 resource "archestra_environment" "first" {
 name="tf-catalog-first"
 namespace="default"
 }
 resource "archestra_environment" "second" {
 name="tf-catalog-second"
 namespace="default"
 }
 resource "archestra_mcp_registry_entry" "source" {
 name="tf-catalog-clone-source"
 remote_config={url="http://127.0.0.1:19999/mcp"}
 }
 resource "archestra_mcp_registry_entry" "test" {
 name="tf-catalog-current-fields"
 cloned_from=archestra_mcp_registry_entry.source.id
 environment_id=archestra_environment.%s.id
 multitenant=false
 remote_config={url="http://127.0.0.1:19999/mcp"}
 }
 `, environment)
	}
	initial := config("first")
	updated := config("second")
	resource.Test(t, resource.TestCase{PreCheck: func() { testAccPreCheck(t) }, ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: initial, Check: resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttrPair("archestra_mcp_registry_entry.test", "cloned_from", "archestra_mcp_registry_entry.source", "id"), resource.TestCheckResourceAttrPair("archestra_mcp_registry_entry.test", "environment_id", "archestra_environment.first", "id"), resource.TestCheckResourceAttr("archestra_mcp_registry_entry.test", "multitenant", "false"))},
		{ResourceName: "archestra_mcp_registry_entry.test", ImportState: true, ImportStateVerify: true},
		{Config: initial, PlanOnly: true},
		{Config: updated, ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("archestra_mcp_registry_entry.test", plancheck.ResourceActionUpdate)}}, Check: resource.TestCheckResourceAttrPair("archestra_mcp_registry_entry.test", "environment_id", "archestra_environment.second", "id")},
		{Config: updated, PlanOnly: true},
	}})
}

// Sharing is managed as a set; [] stops it, and an omitted attribute keeps the
// stored set.
func TestAccCatalogSharedEnvironments(t *testing.T) {
	if os.Getenv("TF_ACC") != "" {
		testAccPreCheck(t)
		if !testAccAPIVersionAtLeast(t, "1.6.0-rc.6") {
			t.Skip("Sharing an MCP server with environments requires API 1.6.0-rc.6")
		}
	}
	const name = "archestra_mcp_registry_entry.test"
	prefix := acctest.RandomWithPrefix("tf-acc-shared-env")
	config := func(shared string) string {
		return fmt.Sprintf(`
resource "archestra_environment" "home" {
  name      = "%[1]s-home"
  namespace = "default"
}
resource "archestra_environment" "a" {
  name      = "%[1]s-a"
  namespace = "default"
}
resource "archestra_environment" "b" {
  name      = "%[1]s-b"
  namespace = "default"
}
resource "archestra_mcp_registry_entry" "test" {
  name           = "%[1]s"
  environment_id = archestra_environment.home.id
  remote_config  = { url = "http://127.0.0.1:19999/mcp" }
  %[2]s
}`, prefix, shared)
	}
	both := config("shared_environment_ids = [archestra_environment.a.id, archestra_environment.b.id]")
	update := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)}}
	resource.Test(t, resource.TestCase{PreCheck: func() { testAccPreCheck(t) }, ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: both, Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(name, "shared_environment_ids.#", "2"),
			resource.TestCheckTypeSetElemAttrPair(name, "shared_environment_ids.*", "archestra_environment.a", "id"),
			resource.TestCheckTypeSetElemAttrPair(name, "shared_environment_ids.*", "archestra_environment.b", "id"),
		)},
		{Config: both, PlanOnly: true},
		{ResourceName: name, ImportState: true, ImportStateVerify: true},
		{Config: config("shared_environment_ids = [archestra_environment.b.id]"), ConfigPlanChecks: update, Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(name, "shared_environment_ids.#", "1"),
			resource.TestCheckTypeSetElemAttrPair(name, "shared_environment_ids.*", "archestra_environment.b", "id"),
		)},
		{Config: config(""), PlanOnly: true},
		{Config: config("shared_environment_ids = []"), ConfigPlanChecks: update, Check: resource.TestCheckResourceAttr(name, "shared_environment_ids.#", "0")},
		{Config: config("shared_environment_ids = []"), PlanOnly: true},
	}})
}
