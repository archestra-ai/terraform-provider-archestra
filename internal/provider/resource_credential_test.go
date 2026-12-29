package provider

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"regexp"
	"testing"

	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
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

// allowedHostsMinimumAPIVersion is the first Archestra release that stores a
// credential's allowed hosts.
const allowedHostsMinimumAPIVersion = "1.6.0-rc.10"

func TestAccRuntimeCredentialResource_AllowedHosts(t *testing.T) {
	key := acctest.RandomWithPrefix("tf-acc-cred-hosts")
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccRequireAgentRuntimeEnabled(t)
			if !testAccAPIVersionAtLeast(t, allowedHostsMinimumAPIVersion) {
				t.Skipf("allowed hosts need Archestra %s or later", allowedHostsMinimumAPIVersion)
			}
		},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccRuntimeCredentialAllowedHostsConfig(key, `["api.example.com", "*.example.org"]`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("archestra_credential.test", tfjsonpath.New("allowed_hosts"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.StringExact("api.example.com"),
						knownvalue.StringExact("*.example.org"),
					})),
				},
			},
			{
				ResourceName:      "archestra_credential.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Clearing the hosts is an in-place PATCH: workloads get the real
			// value again.
			{
				Config: testAccRuntimeCredentialConfig(key, "Example API key", "A key."),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("archestra_credential.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("archestra_credential.test", tfjsonpath.New("allowed_hosts"), knownvalue.SetExact([]knownvalue.Check{})),
				},
			},
		},
	})
}

// sshKeyMinimumAPIVersion is the first Archestra release with SSH key
// credentials.
const sshKeyMinimumAPIVersion = "1.6.0-rc.10"

func TestAccRuntimeCredentialResource_SSHKey(t *testing.T) {
	key := acctest.RandomWithPrefix("tf-acc-cred-ssh")
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	pemKey := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccRequireAgentRuntimeEnabled(t)
			if !testAccAPIVersionAtLeast(t, sshKeyMinimumAPIVersion) {
				t.Skipf("SSH key credentials need Archestra %s or later", sshKeyMinimumAPIVersion)
			}
		},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccRuntimeCredentialSSHKeyConfig(key, pemKey),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("archestra_credential.ssh", tfjsonpath.New("kind"), knownvalue.StringExact("ssh_key")),
					statecheck.ExpectKnownValue("archestra_credential.ssh", tfjsonpath.New("organization_configured"), knownvalue.Bool(true)),
				},
			},
			{
				Config:      testAccRuntimeCredentialSSHKeyConfig(key, "ssh-ed25519 AAAA public"),
				ExpectError: regexp.MustCompile("private key"),
			},
		},
	})
}

func testAccRuntimeCredentialSSHKeyConfig(key, value string) string {
	return fmt.Sprintf(`
resource "archestra_credential" "ssh" {
  key                = %q
  name               = "Deploy key"
  kind               = "ssh_key"
  allow_personal     = false
  allow_organization = true
  organization_value = %q
}
`, key, value)
}

func TestRuntimeCredentialAllowedHostsValidation(t *testing.T) {
	for _, host := range []string{"api.example.com", "*.example.com", "a-b.example.co.uk"} {
		if !networkPolicyDomainRegexp.MatchString(host) {
			t.Errorf("%q should be accepted", host)
		}
	}
	// The API lowercases hosts; accepting other spellings would show a diff
	// on every plan.
	for _, host := range []string{"API.example.com", "https://api.example.com", "api.example.com:443", "api.example.com/v1", "*", "localhost", "*.*.example.com"} {
		if networkPolicyDomainRegexp.MatchString(host) {
			t.Errorf("%q should be refused", host)
		}
	}
}

// Hosts removed from the configuration plan their default, so the update clears
// them. A release without the setting has none to clear and plans no change.
func TestRuntimeCredentialRemovedAllowedHostsPlan(t *testing.T) {
	r := &RuntimeCredentialResource{}
	var sr fwresource.SchemaResponse
	r.Schema(t.Context(), fwresource.SchemaRequest{}, &sr)
	kind := sr.Schema.Type().TerraformType(t.Context())
	state := func(hosts string) tfsdk.State {
		encoded, err := projectStateJSON([]byte(`{"id":"key","key":"key","name":"Key","allowed_hosts":`+hosts+`}`), kind)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := (tfprotov6.RawState{JSON: encoded}).Unmarshal(kind)
		if err != nil {
			t.Fatal(err)
		}
		return tfsdk.State{Schema: sr.Schema, Raw: raw}
	}
	for stored, wantUpdate := range map[string]bool{`["api.example.com"]`: true, `[]`: false, `null`: false} {
		prior, plan := state(stored), tfsdk.Plan(state(`[]`))
		resp := fwresource.ModifyPlanResponse{Plan: plan}
		r.ModifyPlan(t.Context(), fwresource.ModifyPlanRequest{State: prior, Plan: plan, Config: tfsdk.Config(state(`null`))}, &resp)
		if resp.Diagnostics.HasError() {
			t.Fatal(resp.Diagnostics)
		}
		if update := !resp.Plan.Raw.Equal(prior.Raw); update != wantUpdate {
			t.Errorf("stored hosts %s: planned an update %t, want %t", stored, update, wantUpdate)
		}
	}
}

func testAccRuntimeCredentialAllowedHostsConfig(key, hosts string) string {
	return fmt.Sprintf(`
resource "archestra_credential" "test" {
  key           = %q
  name          = "Example API key"
  description   = "A key."
  allowed_hosts = %s
}
`, key, hosts)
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
