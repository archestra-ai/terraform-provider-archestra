package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

const (
	knowledgeOAuthClientGrantMinimumAPIVersion = "1.5.0-rc.24"
	agentOAuthClientGrantMinimumAPIVersion     = "1.6.0-rc.11"
)

func TestPermissionGrantOAuthClientSubject(t *testing.T) {
	subjectType, ok := permissionGrantNestedObject("").Attributes["subject_type"].(schema.StringAttribute)
	if !ok {
		t.Fatal("subject_type is not a string attribute")
	}
	for value, wantError := range map[string]bool{"oauthClient": false, "oauth_client": true} {
		var resp validator.StringResponse
		for _, v := range subjectType.Validators {
			v.ValidateString(t.Context(), validator.StringRequest{Path: path.Root("subject_type"), ConfigValue: types.StringValue(value)}, &resp)
		}
		if resp.Diagnostics.HasError() != wantError {
			t.Errorf("subject_type %q: error = %t, want %t", value, resp.Diagnostics.HasError(), wantError)
		}
	}

	actions := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("use")})
	grant, err := permissionGrantValue("oauthClient", "client-id", actions)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]types.String{
		"subject_type":       types.StringValue("oauthClient"),
		"subject_id":         types.StringValue("client-id"),
		"team_id":            types.StringNull(),
		"service_account_id": types.StringNull(),
	} {
		if got := grant.Attributes()[name]; !got.Equal(want) {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
}

func TestAccPermissionsOAuthClientSubject(t *testing.T) {
	for _, target := range []struct{ resourceType, minimum string }{
		{"archestra_knowledge_base", knowledgeOAuthClientGrantMinimumAPIVersion},
		{"archestra_agent", agentOAuthClientGrantMinimumAPIVersion},
	} {
		t.Run(target.resourceType, func(t *testing.T) {
			if os.Getenv("TF_ACC") != "" {
				testAccPreCheck(t)
				if !testAccAPIVersionAtLeast(t, target.minimum) {
					t.Skipf("OAuth client grants on %s need Archestra %s or later", target.resourceType, target.minimum)
				}
			}
			name := acctest.RandomWithPrefix("tf-acc-oauth-grant")
			address := target.resourceType + ".test"
			config := func(permissions string) string {
				return fmt.Sprintf(`
resource "archestra_oauth_client" "test" {
  name                     = %[1]q
  scopes                   = ["llm:proxy"]
  include_future_providers = true
}

resource %[2]q "test" {
  name        = %[1]q
  permissions = %[3]s
}
`, name, target.resourceType, permissions)
			}
			granted := config(`[{ subject_type = "oauthClient", subject_id = archestra_oauth_client.test.id, actions = ["read", "use"] }]`)
			empty := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { testAccPreCheck(t) },
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{Config: granted, Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(address, "permissions.#", "1"),
						resource.TestCheckTypeSetElemNestedAttrs(address, "permissions.*", map[string]string{"subject_type": "oauthClient", "actions.#": "2"}),
						resource.TestCheckTypeSetElemAttrPair(address, "permissions.*.subject_id", "archestra_oauth_client.test", "id"),
					)},
					{Config: granted, ConfigPlanChecks: empty},
					{Config: config(`[]`), Check: resource.TestCheckResourceAttr(address, "permissions.#", "0")},
				},
			})
		})
	}
}
