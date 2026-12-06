package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestLogArchiveStateValue(t *testing.T) {
	id := "11111111-1111-4111-8111-111111111111"
	picked := uuid.MustParse(id)
	for _, tc := range []struct {
		name    string
		managed bool
		picked  *uuid.UUID
		want    types.String
	}{
		{"picked, managed", true, &picked, types.StringValue(id)},
		{"picked, unmanaged", false, &picked, types.StringValue(id)},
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
	var diags diag.Diagnostics
	if got, ok := logArchiveRequest("", &diags); !ok || got.BlobProviderId != nil {
		t.Fatalf(`"" = %v, want a null blobProviderId`, got)
	}
	if encoded, _ := json.Marshal(client.UpdateLogArchiveJSONRequestBody{}); string(encoded) != `{"blobProviderId":null}` {
		t.Fatalf("stop archiving encodes as %s", encoded)
	}
	if got, ok := logArchiveRequest(id, &diags); !ok || got.BlobProviderId == nil || got.BlobProviderId.String() != id {
		t.Fatalf("uuid = %v", got)
	}
	for value, ok := range map[string]bool{"": true, id: true, "11111111-1111-4111-8111-11111111111A": false, "provider": false} {
		if logArchiveBlobProviderRegexp.MatchString(value) != ok {
			t.Fatalf("validator on %q: want %v", value, ok)
		}
	}
}

// A release without the endpoint (404) leaves the attribute unmanaged, and
// fails only when it is configured.
func TestLogArchiveCalls(t *testing.T) {
	id := "11111111-1111-4111-8111-111111111111"
	status, picked := http.StatusOK, `null`
	var patched string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path != "/base/api/organization/log-archive" || req.Header.Get("Authorization") != "key" {
			t.Errorf("request %s %s, auth %q", req.Method, req.URL.Path, req.Header.Get("Authorization"))
		}
		if req.Method == http.MethodPatch {
			body, _ := io.ReadAll(req.Body)
			patched = string(body)
			picked = `"` + id + `"`
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if status == http.StatusNotFound {
			// Fastify's default body on releases without the route.
			fmt.Fprint(w, `{"message":"Route GET:/api/organization/log-archive not found","error":"Not Found","statusCode":404}`)
			return
		}
		fmt.Fprintf(w, `{"blobProviderId":%s,"afterDays":35}`, picked)
	}))
	defer server.Close()
	api, err := client.NewClientWithResponses(server.URL+"/base", client.WithRequestEditorFn(func(_ context.Context, req *http.Request) error {
		req.Header.Set("Authorization", "key")
		return nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	r := &OrganizationSettingsResource{client: api}
	ctx := context.Background()

	var diags diag.Diagnostics
	plan := tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{logArchiveAttribute: tftypes.String}}, map[string]tftypes.Value{logArchiveAttribute: tftypes.NewValue(tftypes.String, id)})
	r.applyLogArchive(ctx, plan, tftypes.NewValue(plan.Type(), nil), &diags)
	if diags.HasError() || patched != `{"blobProviderId":"`+id+`"}` {
		t.Fatalf("patch body %q, diags %v", patched, diags)
	}
	data := OrganizationSettingsResourceModel{LogArchiveBlobProviderID: types.StringValue(id)}
	r.readLogArchive(ctx, &data, &diags)
	if diags.HasError() || data.LogArchiveBlobProviderID.ValueString() != id {
		t.Fatalf("read %v, diags %v", data.LogArchiveBlobProviderID, diags)
	}

	status = http.StatusNotFound
	unmanaged := OrganizationSettingsResourceModel{LogArchiveBlobProviderID: types.StringNull()}
	r.readLogArchive(ctx, &unmanaged, &diags)
	if diags.HasError() || !unmanaged.LogArchiveBlobProviderID.IsNull() {
		t.Fatalf("unmanaged on 404: %v, diags %v", unmanaged.LogArchiveBlobProviderID, diags)
	}
	r.readLogArchive(ctx, &data, &diags)
	if !diags.HasError() || diags[0].Summary() != "Log archive unavailable" {
		t.Fatalf("expected an unavailable error for a configured archive on a release without it, got %v", diags)
	}
	var patchDiags diag.Diagnostics
	r.applyLogArchive(ctx, tftypes.NewValue(plan.Type(), map[string]tftypes.Value{logArchiveAttribute: tftypes.NewValue(tftypes.String, "")}), plan, &patchDiags)
	if !patchDiags.HasError() || patchDiags[0].Summary() != "Log archive unavailable" {
		t.Fatalf("expected an unavailable error when updating on a release without it, got %v", patchDiags)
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
