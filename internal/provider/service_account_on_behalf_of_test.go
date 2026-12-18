package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAccServiceAccountOnBehalfOf(t *testing.T) {
	if os.Getenv("TF_ACC") != "" {
		testAccPreCheck(t)
		if !testAccAPIVersionAtLeast(t, "1.6.0-rc.5") {
			t.Skip("Acting on behalf of a person requires API 1.6.0-rc.5")
		}
	}
	email := os.Getenv("ARCHESTRA_ADMIN_EMAIL")
	if email == "" {
		email = "admin@example.com"
	}
	config := func(agents string) string {
		onBehalfOf := ""
		if agents != "" {
			onBehalfOf = fmt.Sprintf(`on_behalf_of = {
  user_id   = data.archestra_user.person.id
  agent_ids = [%s]
 }`, agents)
		}
		return fmt.Sprintf(`data "archestra_user" "person" {
 email = %q
}

resource "archestra_agent" "a" {
 name = "tf-on-behalf-of-a"
}

resource "archestra_agent" "b" {
 name = "tf-on-behalf-of-b"
}

resource "archestra_service_account" "test" {
 name = "tf-on-behalf-of"
 role = "member"
 %s
}`, email, onBehalfOf)
	}
	const sa = "archestra_service_account.test"
	resource.Test(t, resource.TestCase{PreCheck: func() { testAccPreCheck(t) }, ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config("archestra_agent.a.id"), Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttrPair(sa, "on_behalf_of.user_id", "data.archestra_user.person", "id"),
			resource.TestCheckResourceAttr(sa, "on_behalf_of.agent_ids.#", "1"),
			resource.TestCheckResourceAttr(sa, "on_behalf_of_status", "pending_approval"),
		)},
		{ResourceName: sa, ImportState: true, ImportStateVerify: true},
		{Config: config("archestra_agent.a.id, archestra_agent.b.id"), Check: resource.TestCheckResourceAttr(sa, "on_behalf_of.agent_ids.#", "2")},
		{Config: config("archestra_agent.a.id, archestra_agent.b.id"), ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}},
		{Config: config(""), Check: resource.ComposeTestCheckFunc(
			resource.TestCheckNoResourceAttr(sa, "on_behalf_of"),
			resource.TestCheckNoResourceAttr(sa, "on_behalf_of_status"),
		)},
		{Config: config(""), PlanOnly: true},
	}})
}
