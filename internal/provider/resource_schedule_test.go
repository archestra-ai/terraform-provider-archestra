package provider

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"testing"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// TestAccScheduleTriggerResource exercises Create / Read / Update / Import.
func TestAccScheduleTriggerResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccScheduleTriggerResourceConfig("Initial Trigger", "0 9 * * 1-5", "America/New_York", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("archestra_schedule.test", "name", "Initial Trigger"),
					resource.TestCheckResourceAttr("archestra_schedule.test", "cron_expression", "0 9 * * 1-5"),
					resource.TestCheckResourceAttr("archestra_schedule.test", "timezone", "America/New_York"),
					resource.TestCheckResourceAttr("archestra_schedule.test", "enabled", "true"),
					resource.TestCheckResourceAttrSet("archestra_schedule.test", "id"),
					resource.TestCheckResourceAttrSet("archestra_schedule.test", "actor_user_id"),
					resource.TestCheckResourceAttrSet("archestra_schedule.test", "created_at"),
				),
			},
			// Idempotency pin: catches Read-side state-drift bugs.
			{
				Config: testAccScheduleTriggerResourceConfig("Initial Trigger", "0 9 * * 1-5", "America/New_York", true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				ResourceName:            "archestra_schedule.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"last_executed_at"},
			},
			{
				Config: testAccScheduleTriggerResourceConfig("Renamed Trigger", "*/30 * * * *", "UTC", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("archestra_schedule.test", "name", "Renamed Trigger"),
					resource.TestCheckResourceAttr("archestra_schedule.test", "cron_expression", "*/30 * * * *"),
					resource.TestCheckResourceAttr("archestra_schedule.test", "timezone", "UTC"),
					resource.TestCheckResourceAttr("archestra_schedule.test", "enabled", "false"),
				),
			},
		},
	})
}

// TestAccScheduleTriggerResource_InvalidCronRejected verifies the
// backend rejects malformed cron expressions at apply.
// The first release after archestra-ai/archestra#11384, which made projectId
// optional on schedule creation.
const scheduleWithoutProjectMinimumAPIVersion = "1.5.0-rc.47"

// Without project_id the platform creates a private project named after the
// trigger, and the provider reads its ID back and keeps it across plans.
func TestAccScheduleTriggerResource_WithoutProject(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests are disabled")
	}
	if !testAccAPIVersionAtLeast(t, scheduleWithoutProjectMinimumAPIVersion) {
		t.Skip("A schedule without a project requires API " + scheduleWithoutProjectMinimumAPIVersion)
	}
	config := `
resource "archestra_agent" "test" {
  name = "schedule-trigger-no-project-agent"
}

resource "archestra_schedule" "test" {
  name             = "schedule-without-project"
  agent_id         = archestra_agent.test.id
  message_template = "Generate the report."
  cron_expression  = "0 9 * * *"
  timezone         = "UTC"
}
`
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr("archestra_schedule.test", "project_id", uuidRegexp),
					resource.TestCheckResourceAttrSet("archestra_schedule.test", "actor_user_id"),
				),
			},
			// The created project stays: no diff on the next plan.
			{Config: config, PlanOnly: true},
		},
	})
}

// The first release that names a schedule left unnamed.
const scheduleAutoNameMinimumAPIVersion = "1.6.0-rc.1"

// Without name the platform names the schedule after its agent, and the
// provider keeps that name across plans.
func TestAccScheduleTriggerResource_WithoutName(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests are disabled")
	}
	if !testAccAPIVersionAtLeast(t, scheduleAutoNameMinimumAPIVersion) {
		t.Skip("An unnamed schedule requires API " + scheduleAutoNameMinimumAPIVersion)
	}
	config := `
resource "archestra_agent" "test" {
  name = "schedule-trigger-unnamed-agent"
}

resource "archestra_project" "test" {
  name             = "Unnamed schedule test project"
  default_agent_id = archestra_agent.test.id
}

resource "archestra_schedule" "first" {
  project_id       = archestra_project.test.id
  agent_id         = archestra_agent.test.id
  message_template = "Generate the report."
  cron_expression  = "0 9 * * *"
  timezone         = "UTC"
}

resource "archestra_schedule" "second" {
  project_id       = archestra_project.test.id
  agent_id         = archestra_agent.test.id
  message_template = "Generate the second report."
  cron_expression  = "0 10 * * *"
  timezone         = "UTC"
  depends_on       = [archestra_schedule.first]
}
`
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("archestra_schedule.first", "name", "Scheduled schedule-trigger-unnamed-agent run"),
					resource.TestCheckResourceAttr("archestra_schedule.second", "name", "Scheduled schedule-trigger-unnamed-agent run (2)"),
				),
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:            "archestra_schedule.first",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"last_executed_at"},
			},
		},
	})
}

func TestAccScheduleTriggerResource_WithoutProjectOrNameRejected(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "archestra_schedule" "test" {
  agent_id         = "00000000-0000-4000-8000-000000000000"
  message_template = "Generate the report."
  cron_expression  = "0 9 * * *"
  timezone         = "UTC"
}
`,
				ExpectError: regexp.MustCompile("Missing Schedule Name"),
			},
		},
	})
}

func TestAccScheduleTriggerResource_InvalidCronRejected(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccScheduleTriggerResourceConfig("Bad Cron", "not-a-cron", "UTC", true),
				ExpectError: regexp.MustCompile(`(?i)cron`),
			},
		},
	})
}

// TestAccScheduleTriggerResource_InvalidTimezoneRejected verifies the
// backend rejects non-IANA timezones at apply.
func TestAccScheduleTriggerResource_InvalidTimezoneRejected(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccScheduleTriggerResourceConfig("Bad TZ", "0 9 * * *", "Mars/Olympus_Mons", true),
				ExpectError: regexp.MustCompile(`(?i)timezone`),
			},
		},
	})
}

// TestAccScheduleTriggerResource_RecoversFromBackendDelete pins the
// Read-404 recovery contract: backend delete out-of-band → next refresh
// drops from state → plan recreates.
func TestAccScheduleTriggerResource_RecoversFromBackendDelete(t *testing.T) {
	var capturedID string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccScheduleTriggerResourceConfig("Recovery Trigger", "0 9 * * 1-5", "UTC", true),
				Check: func(s *terraform.State) error {
					rs, ok := s.RootModule().Resources["archestra_schedule.test"]
					if !ok {
						return fmt.Errorf("archestra_schedule.test not in state")
					}
					capturedID = rs.Primary.Attributes["id"]
					if capturedID == "" {
						return fmt.Errorf("captured id is empty")
					}
					return nil
				},
			},
			{
				PreConfig: func() {
					if capturedID == "" {
						t.Fatal("OOB delete: capturedID empty (step 1 didn't run?)")
					}
					c, err := client.NewClientWithResponses(
						os.Getenv("ARCHESTRA_BASE_URL"),
						client.WithRequestEditorFn(func(_ context.Context, req *http.Request) error {
							req.Header.Set("Authorization", os.Getenv("ARCHESTRA_API_KEY"))
							return nil
						}),
					)
					if err != nil {
						t.Fatalf("OOB delete: build client: %s", err)
					}
					id, err := uuid.Parse(capturedID)
					if err != nil {
						t.Fatalf("OOB delete: parse id: %s", err)
					}
					delResp, err := c.DeleteScheduleTriggerWithResponse(t.Context(), id)
					if err != nil {
						t.Fatalf("OOB delete: %s", err)
					}
					if delResp.StatusCode() != 200 && delResp.StatusCode() != 204 && delResp.StatusCode() != 404 {
						t.Fatalf("OOB delete: unexpected status %d: %s", delResp.StatusCode(), string(delResp.Body))
					}
				},
				Config: testAccScheduleTriggerResourceConfig("Recovery Trigger", "0 9 * * 1-5", "UTC", true),
				Check: func(s *terraform.State) error {
					rs, ok := s.RootModule().Resources["archestra_schedule.test"]
					if !ok {
						return fmt.Errorf("archestra_schedule.test not in state after recovery apply")
					}
					if rs.Primary.Attributes["id"] == "" || rs.Primary.Attributes["id"] == capturedID {
						return fmt.Errorf("recovery did not produce a new id (got %q, captured %q)", rs.Primary.Attributes["id"], capturedID)
					}
					return nil
				},
			},
		},
	})
}

func testAccScheduleTriggerResourceConfig(name, cron, tz string, enabled bool) string {
	return fmt.Sprintf(`
resource "archestra_agent" "test" {
  name = "schedule-trigger-test-agent"
}

resource "archestra_project" "test" {
name="Schedule test project"
default_agent_id=archestra_agent.test.id
}

resource "archestra_schedule" "test" {
 project_id=archestra_project.test.id
  name             = %[1]q
  agent_id         = archestra_agent.test.id
  message_template = "Generate the report."
  cron_expression  = %[2]q
  timezone         = %[3]q
  enabled          = %[4]t
}
`, name, cron, tz, enabled)
}

// The first release that runs a schedule as a service account.
const scheduleServiceAccountMinimumAPIVersion = "1.6.0-rc.6"

// A schedule runs as the account it names, reads it back from its actor, and
// is replaced when it names another: a schedule never changes who it runs as.
func TestAccScheduleTriggerResource_ServiceAccount(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests are disabled")
	}
	if !testAccAPIVersionAtLeast(t, scheduleServiceAccountMinimumAPIVersion) {
		t.Skip("A schedule that runs as a service account requires API " + scheduleServiceAccountMinimumAPIVersion)
	}
	config := func(account string) string {
		return fmt.Sprintf(`
resource "archestra_service_account" "a" {
  name = "tf-acc-schedule-runner-a"
  role = "member"
}

resource "archestra_service_account" "b" {
  name = "tf-acc-schedule-runner-b"
  role = "member"
}

resource "archestra_agent" "test" {
  name = "schedule-trigger-service-account-agent"
  permissions = [
    { subject_type = "serviceAccount", subject_id = archestra_service_account.a.id, actions = ["read", "use"] },
    { subject_type = "serviceAccount", subject_id = archestra_service_account.b.id, actions = ["read", "use"] },
  ]
}

# The replacement below needs a project of its own: one the platform creates
# for a schedule outlives it, so re-creating the schedule would collide with it.
resource "archestra_project" "test" {
  name             = "schedule-as-service-account"
  default_agent_id = archestra_agent.test.id
}

resource "archestra_schedule" "test" {
  project_id         = archestra_project.test.id
  name               = "schedule-as-service-account"
  agent_id           = archestra_agent.test.id
  service_account_id = archestra_service_account.%s.id
  message_template   = "Generate the report."
  cron_expression    = "0 9 * * *"
  timezone           = "UTC"
}
`, account)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("a"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair("archestra_schedule.test", "service_account_id", "archestra_service_account.a", "id"),
					resource.TestCheckResourceAttrWith("archestra_schedule.test", "actor_user_id", func(value string) error {
						if !regexp.MustCompile("^service-account:").MatchString(value) {
							return fmt.Errorf("actor %q is not a service account", value)
						}
						return nil
					}),
				),
			},
			{Config: config("a"), PlanOnly: true},
			{
				Config: config("b"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("archestra_schedule.test", plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.TestCheckResourceAttrPair("archestra_schedule.test", "service_account_id", "archestra_service_account.b", "id"),
			},
			{
				ResourceName:            "archestra_schedule.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"last_executed_at"},
			},
		},
	})
}
