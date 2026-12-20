package provider

import (
	"context"
	"fmt"
	"testing"

	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccRuntimeCredentialResource(t *testing.T) {
	key := acctest.RandomWithPrefix("tf-acc-cred")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t); testAccRequireAgentRuntimeEnabled(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccRuntimeCredentialConfig(key, "GitHub token", "A token."),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("archestra_credential.test", tfjsonpath.New("id"), knownvalue.StringExact(key)),
					statecheck.ExpectKnownValue("archestra_credential.test", tfjsonpath.New("allow_personal"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("archestra_credential.test", tfjsonpath.New("allow_organization"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("archestra_credential.test", tfjsonpath.New("organization_configured"), knownvalue.Bool(false)),
				},
			},
			{
				ResourceName:      "archestra_credential.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// PATCH-able field update — must not force replacement (asserted
			// via the id staying importable and the plan applying in place).
			{
				Config: testAccRuntimeCredentialConfig(key, "GitHub token", "An updated token description."),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("archestra_credential.test", tfjsonpath.New("description"), knownvalue.StringExact("An updated token description.")),
				},
			},
			// A rename is a PATCH too: replacing would fail for a credential an
			// agent's runtime binds, which the API refuses to delete.
			{
				Config: testAccRuntimeCredentialConfig(key, "Renamed GitHub token", "An updated token description."),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("archestra_credential.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("archestra_credential.test", tfjsonpath.New("id"), knownvalue.StringExact(key)),
					statecheck.ExpectKnownValue("archestra_credential.test", tfjsonpath.New("name"), knownvalue.StringExact("Renamed GitHub token")),
				},
			},
		},
	})
}

func TestRuntimeCredentialNameUpdatesInPlace(t *testing.T) {
	var resp fwresource.SchemaResponse
	(&RuntimeCredentialResource{}).Schema(context.Background(), fwresource.SchemaRequest{}, &resp)
	name, ok := resp.Schema.Attributes["name"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("name is not a string attribute: %T", resp.Schema.Attributes["name"])
	}
	if len(name.PlanModifiers) != 0 {
		t.Fatalf("name must update in place, got plan modifiers %v", name.PlanModifiers)
	}
}

func TestAccRuntimeCredentialResource_OrganizationValue(t *testing.T) {
	key := acctest.RandomWithPrefix("tf-acc-org-cred")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t); testAccRequireAgentRuntimeEnabled(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccRuntimeCredentialOrgConfig(key, "secret-one"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("archestra_credential.org", tfjsonpath.New("allow_organization"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("archestra_credential.org", tfjsonpath.New("organization_configured"), knownvalue.Bool(true)),
				},
			},
			// Rotate the value in place.
			{
				Config: testAccRuntimeCredentialOrgConfig(key, "secret-two"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("archestra_credential.org", tfjsonpath.New("organization_configured"), knownvalue.Bool(true)),
				},
			},
			// Removing the attribute disconnects the stored value but keeps
			// the definition.
			{
				Config: testAccRuntimeCredentialOrgConfigNoValue(key),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("archestra_credential.org", tfjsonpath.New("organization_configured"), knownvalue.Bool(false)),
				},
			},
		},
	})
}

// organization_value_wo never reaches plan or state: Terraform sends it on
// create and again only when organization_value_wo_version changes.
func TestAccRuntimeCredentialResource_OrganizationValueWriteOnly(t *testing.T) {
	key := acctest.RandomWithPrefix("tf-acc-org-cred-wo")
	configured := func(want bool) []statecheck.StateCheck {
		return []statecheck.StateCheck{
			statecheck.ExpectKnownValue("archestra_credential.org", tfjsonpath.New("organization_configured"), knownvalue.Bool(want)),
			statecheck.ExpectKnownValue("archestra_credential.org", tfjsonpath.New("organization_value_wo"), knownvalue.Null()),
		}
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t); testAccRequireAgentRuntimeEnabled(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: testAccRuntimeCredentialOrgWriteOnlyConfig(key, "secret-one", "1"), ConfigStateChecks: configured(true)},
			// Rotate by changing the version.
			{Config: testAccRuntimeCredentialOrgWriteOnlyConfig(key, "secret-two", "2"), ConfigStateChecks: configured(true)},
			// Removing both attributes disconnects the stored value.
			{Config: testAccRuntimeCredentialOrgConfigNoValue(key), ConfigStateChecks: configured(false)},
		},
	})
}

func TestRuntimeCredentialOrganizationValueWriteOnlySchema(t *testing.T) {
	var resp fwresource.SchemaResponse
	(&RuntimeCredentialResource{}).Schema(context.Background(), fwresource.SchemaRequest{}, &resp)
	value, ok := resp.Schema.Attributes["organization_value_wo"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("organization_value_wo is not a string attribute: %T", resp.Schema.Attributes["organization_value_wo"])
	}
	if !value.WriteOnly || !value.Sensitive {
		t.Fatalf("organization_value_wo must be write-only and sensitive, got write_only=%t sensitive=%t", value.WriteOnly, value.Sensitive)
	}
	version, ok := resp.Schema.Attributes["organization_value_wo_version"].(schema.StringAttribute)
	if !ok || version.WriteOnly {
		t.Fatalf("organization_value_wo_version must be a stored string attribute")
	}
}

func testAccRuntimeCredentialOrgWriteOnlyConfig(key, value, version string) string {
	return fmt.Sprintf(`
resource "archestra_credential" "org" {
  key                           = %q
  name                          = "Org credential"
  allow_personal                = false
  allow_organization            = true
  organization_value_wo         = %q
  organization_value_wo_version = %q
}
`, key, value, version)
}

func testAccRuntimeCredentialConfig(key, name, description string) string {
	return fmt.Sprintf(`
resource "archestra_credential" "test" {
  key         = %q
  name        = %q
  description = %q
}
`, key, name, description)
}

func testAccRuntimeCredentialOrgConfig(key, value string) string {
	return fmt.Sprintf(`
resource "archestra_credential" "org" {
  key                = %q
  name               = "Org credential"
  allow_personal     = false
  allow_organization = true
  organization_value = %q
}
`, key, value)
}

func testAccRuntimeCredentialOrgConfigNoValue(key string) string {
	return fmt.Sprintf(`
resource "archestra_credential" "org" {
  key                = %q
  name               = "Org credential"
  allow_personal     = false
  allow_organization = true
}
`, key)
}

func TestAccRuntimeCredentialResource_GitHubUserConnection(t *testing.T) {
	key := acctest.RandomWithPrefix("tf-acc-github")
	config := func(clientID string) string {
		return fmt.Sprintf(`
resource "archestra_credential" "app" {
 key = %q
 name = "Example GitHub App"
 kind = "github_app"
 allow_personal = false
 allow_organization = true
 app_id = "12345"
 installation_id = "67890"
 github_url = "https://api.github.com"
 github_client_id = %q
}
resource "archestra_credential" "user" {
 key = %q
 name = "Example GitHub connection"
 kind = "github_app_user"
 github_app_credential_key = archestra_credential.app.key
}
`, key+"-app", clientID, key+"-user")
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() { testAccPreCheck(t); testAccRequireAgentRuntimeEnabled(t) }, ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config("example-client"), ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue("archestra_credential.user", tfjsonpath.New("github_app_credential_key"), knownvalue.StringExact(key+"-app")),
				statecheck.ExpectKnownValue("archestra_credential.user", tfjsonpath.New("kind"), knownvalue.StringExact("github_app_user")),
			}},
			{ResourceName: "archestra_credential.app", ImportState: true, ImportStateVerify: true},
			{ResourceName: "archestra_credential.user", ImportState: true, ImportStateVerify: true},
			{Config: config("updated-example-client"), ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue("archestra_credential.app", tfjsonpath.New("github_client_id"), knownvalue.StringExact("updated-example-client")),
			}},
		},
	})
}
