package provider

import (
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestLogArchiveStateValue(t *testing.T) {
	id := "11111111-1111-4111-8111-111111111111"
	for _, tc := range []struct {
		name    string
		managed bool
		picked  *string
		want    types.String
	}{
		{"picked, managed", true, &id, types.StringValue(id)},
		{"picked, unmanaged", false, &id, types.StringValue(id)},
		{"none, managed", true, nil, types.StringValue("")},
		{"none, unmanaged", false, nil, types.StringNull()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := logArchiveStateValue(tc.managed, tc.picked); !got.Equal(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestLogArchiveRequest(t *testing.T) {
	id := "11111111-1111-4111-8111-111111111111"
	if got := logArchiveRequest(""); !reflect.DeepEqual(got, map[string]*string{"blobProviderId": nil}) {
		t.Fatalf(`"" = %v, want a null blobProviderId`, got)
	}
	if got := logArchiveRequest(id); got["blobProviderId"] == nil || *got["blobProviderId"] != id {
		t.Fatalf("uuid = %v", got)
	}
	for value, ok := range map[string]bool{"": true, id: true, "11111111-1111-4111-8111-11111111111A": false, "provider": false} {
		if logArchiveBlobProviderRegexp.MatchString(value) != ok {
			t.Fatalf("validator on %q: want %v", value, ok)
		}
	}
}

// Connection tests are skipped so CI needs no bucket. Ends with "" so other
// tests on the stack see no archive.
func TestAccOrganizationSettingsLogArchive(t *testing.T) {
	if os.Getenv("TF_ACC") != "" {
		testAccPreCheck(t)
		testAccRequireEnterprise(t)
		if !testAccAPIVersionAtLeast(t, "1.5.0-rc.51") {
			t.Skip("The log archive requires API 1.5.0-rc.51")
		}
	}
	const name = "archestra_organization_settings.test"
	prefix := acctest.RandomWithPrefix("tf-acc-log-archive")
	config := func(value string) string {
		return fmt.Sprintf(`
resource "archestra_blob_provider" "a" {
  name                 = "%[1]s-a"
  skip_connection_test = true
  gcs = { bucket = "tf-acc-bucket", auth_method = "application_default" }
}
resource "archestra_blob_provider" "b" {
  name                 = "%[1]s-b"
  skip_connection_test = true
  gcs = { bucket = "tf-acc-bucket-b", auth_method = "application_default" }
}
resource "archestra_organization_settings" "test" {
  log_archive_blob_provider_id = %[2]s
}`, prefix, value)
	}
	update := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)}}
	empty := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}
	resource.Test(t, resource.TestCase{PreCheck: func() { testAccPreCheck(t) }, ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config("archestra_blob_provider.a.id"), Check: resource.TestCheckResourceAttrPair(name, logArchiveAttribute, "archestra_blob_provider.a", "id")},
		{Config: config("archestra_blob_provider.a.id"), ConfigPlanChecks: empty},
		{ResourceName: name, ImportState: true, ImportStateVerify: true},
		{Config: config("archestra_blob_provider.b.id"), ConfigPlanChecks: update, Check: resource.TestCheckResourceAttrPair(name, logArchiveAttribute, "archestra_blob_provider.b", "id")},
		{Config: config(`""`), ConfigPlanChecks: update, Check: resource.TestCheckResourceAttr(name, logArchiveAttribute, "")},
		{Config: config(`""`), ConfigPlanChecks: empty},
	}})
}
