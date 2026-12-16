package provider

import (
	"fmt"
	"regexp"
	"testing"

	tfresource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAzureIdentityConfigValidation(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"other provider", `llm_provider = "openai"`, "Invalid Credential Provider"},
		{"api key", "llm_provider = \"azure\"\n api_key = \"synthetic\"", "Conflicting Credentials"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := fmt.Sprintf(`provider "archestra" {
 base_url = "http://127.0.0.1:9"
 api_key = "fixture-key"
}
resource "archestra_model_provider" "test" {
 name = "keyless"
 %s
 azure_identity = { tenant_id = %q }
}`, tc.body, testTenantID)
			tfresource.UnitTest(t, tfresource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps:                    []tfresource.TestStep{{Config: config, PlanOnly: true, ExpectError: regexp.MustCompile(regexp.QuoteMeta(tc.want))}},
			})
		})
	}
}
