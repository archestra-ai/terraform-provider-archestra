package provider

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// The first release with webhook triggers.
const webhookTriggerMinimumAPIVersion = "1.6.0-rc.8"

// TestAccWebhookTriggerResource creates a trigger with a write-only secret,
// changes its configuration, rotates the secret and imports it.
func TestAccWebhookTriggerResource(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests are disabled")
	}
	if !testAccAPIVersionAtLeast(t, webhookTriggerMinimumAPIVersion) {
		t.Skip("Webhook triggers require API " + webhookTriggerMinimumAPIVersion)
	}
	const name = "archestra_webhook_trigger.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t); testAccRequireEnterprise(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWebhookTriggerConfig("New issues", "1", `{ "/action" = ["created"] }`, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "name", "New issues"),
					resource.TestCheckResourceAttr(name, "signature_scheme", "hmac_sha256"),
					resource.TestCheckResourceAttr(name, "hmac.signature_header", "x-hub-signature-256"),
					resource.TestCheckResourceAttr(name, "hmac.signature_prefix", "sha256="),
					resource.TestCheckNoResourceAttr(name, "hmac.timestamp_header"),
					resource.TestCheckResourceAttr(name, "enabled", "true"),
					resource.TestCheckResourceAttr(name, "has_secret", "true"),
					resource.TestCheckResourceAttr(name, "fields.issue", "/issue/html_url"),
					resource.TestCheckResourceAttr(name, "filters./action.0", "created"),
					resource.TestCheckResourceAttr(name, "group_fields.#", "0"),
					resource.TestCheckNoResourceAttr(name, "cooldown_seconds"),
					resource.TestCheckNoResourceAttr(name, "secret_wo"),
					resource.TestMatchResourceAttr(name, "url", regexp.MustCompile(`/api/webhooks/triggers/[0-9a-f-]{36}$`)),
					resource.TestCheckResourceAttrSet(name, "actor_user_id"),
				),
			},
			{
				Config: testAccWebhookTriggerConfig("New issues", "1", `{ "/action" = ["created"] }`, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: testAccWebhookTriggerConfig("Renamed", "2", `{}`, `
  group_fields     = ["issue"]
  cooldown_seconds = 600
  previous_secret_valid_seconds = 300`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "name", "Renamed"),
					resource.TestCheckResourceAttr(name, "filters.%", "0"),
					resource.TestCheckResourceAttr(name, "group_fields.0", "issue"),
					resource.TestCheckResourceAttr(name, "cooldown_seconds", "600"),
					resource.TestCheckResourceAttr(name, "has_secret", "true"),
				),
			},
			{
				ResourceName:            name,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"secret_wo_version", "previous_secret_valid_seconds"},
			},
		},
	})
}

func testAccWebhookTriggerConfig(triggerName, secretVersion, filters, extra string) string {
	return fmt.Sprintf(`
resource "archestra_agent" "test" {
  name = "webhook-trigger-test-agent"
}

resource "archestra_webhook_trigger" "test" {
  name              = %q
  agent_id          = archestra_agent.test.id
  signature_scheme  = "hmac_sha256"
  hmac = {
    signature_header   = "x-hub-signature-256"
    signature_prefix   = "sha256="
    delivery_id_header = "x-github-delivery"
  }
  secret_wo         = "acceptance-test-signing-secret-v%s"
  secret_wo_version = %q
  instructions      = "Triage this issue."
  fields            = { issue = "/issue/html_url" }
  filters           = %s
%s
}
`, triggerName, secretVersion, secretVersion, filters, extra)
}
