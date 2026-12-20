package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// The database (null) reads as "", and "" is sent back as null; a response
// without the setting leaves it null.
func TestOrganizationFileStorageMapping(t *testing.T) {
	const id = "11111111-1111-4111-8111-111111111111"
	for body, want := range map[string]types.String{
		`{"fileStorageBlobProviderId":"` + id + `"}`: types.StringValue(id),
		`{"fileStorageBlobProviderId":null}`:         types.StringValue(""),
		`{}`:                                         types.StringNull(),
	} {
		var data OrganizationSettingsResourceModel
		var diags diag.Diagnostics
		flattenCurrentOrganizationSettings(&data, []byte(body), &diags)
		if diags.HasError() || !data.FileStorageBlobProviderID.Equal(want) {
			t.Errorf("%s: got %v, want %v, diags %v", body, data.FileStorageBlobProviderID, want, diags)
		}
	}
	if emptyStringAsNull("") != nil || emptyStringAsNull(id) != id {
		t.Fatal(`emptyStringAsNull must send "" as null and keep IDs`)
	}
}

// Connection tests are skipped so CI needs no volume or bucket. Ends with ""
// so other tests on the stack store files in the database.
func TestAccOrganizationSettingsFileStorage(t *testing.T) {
	if os.Getenv("TF_ACC") != "" {
		testAccPreCheck(t)
		if !testAccAPIVersionAtLeast(t, "1.6.0-rc.6") {
			t.Skip("File storage on a blob provider requires API 1.6.0-rc.6")
		}
	}
	const name = "archestra_organization_settings.test"
	const attribute = "file_storage_blob_provider_id"
	prefix := acctest.RandomWithPrefix("tf-acc-file-storage")
	config := func(value string) string {
		return fmt.Sprintf(`
resource "archestra_blob_provider" "a" {
  name                 = "%[1]s-a"
  skip_connection_test = true
  filesystem           = { key_prefix = "files" }
}
resource "archestra_blob_provider" "b" {
  name                 = "%[1]s-b"
  skip_connection_test = true
  gcs = { bucket = "tf-acc-bucket", auth_method = "application_default" }
}
resource "archestra_organization_settings" "test" {
  file_storage_blob_provider_id = %[2]s
}`, prefix, value)
	}
	update := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)}}
	empty := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}
	resource.Test(t, resource.TestCase{PreCheck: func() { testAccPreCheck(t) }, ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config("archestra_blob_provider.a.id"), Check: resource.TestCheckResourceAttrPair(name, attribute, "archestra_blob_provider.a", "id")},
		{Config: config("archestra_blob_provider.a.id"), ConfigPlanChecks: empty},
		{ResourceName: name, ImportState: true, ImportStateVerify: true},
		{Config: config("archestra_blob_provider.b.id"), ConfigPlanChecks: update, Check: resource.TestCheckResourceAttrPair(name, attribute, "archestra_blob_provider.b", "id")},
		{Config: config(`""`), ConfigPlanChecks: update, Check: resource.TestCheckResourceAttr(name, attribute, "")},
		{Config: config(`""`), ConfigPlanChecks: empty},
	}})
}
