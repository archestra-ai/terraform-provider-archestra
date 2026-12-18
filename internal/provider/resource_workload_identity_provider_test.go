package provider

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	tfresource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const testWorkloadIdentityJwks = `{"keys":[{"kty":"RSA","use":"sig","alg":"RS256","kid":"tf-acc","e":"AQAB","n":"sl3hCdxyc_2jGjEmXAsvwpZI8FgpgaDtujMlUQSee4QiMEx_xSeZ6gXsk3QV1znJUku9IsI93T5JyuRupdGBohpJZ6ufu97rwHeQkbCRn1IcHQuzf-QvbfLeAJmiFUiBJy6orORig9lCtEMJrvgTtAbv5tR1lngKXb3Fyo9jIOCZ_sx9c0aaZdUMay7U0kFRrtPgNxjq2_TNJCWmW8wnHAJ1UIXaYT6HzZ-enMlUSsWS8jo5tC9boIEAnYY_59txmhfNXZzWu0wVRSH-NxGnLH4_d_f39v7DlsN7qJ-QI8ApY2iH6OtbclWyGJNaUKOImf7j-40M1qD3E75weeB-mw"}]}`

func TestFlattenWorkloadIdentityProvider(t *testing.T) {
	t.Parallel()
	var data WorkloadIdentityProviderResourceModel
	var diags diag.Diagnostics
	flattenWorkloadIdentityProvider(&data, []byte(`{
		"id": "00000000-0000-4000-8000-000000000001", "name": "CI", "issuer": "https://ci.example.com",
		"keySource": "inline_jwks", "jwksUrl": null, "jwks": {"keys": [{"kty": "EC"}]},
		"createdAt": "2026-12-18T10:00:00.000Z", "updatedAt": "2026-12-18T10:00:00.000Z", "trustedBy": []
	}`), &diags)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if data.KeySource.ValueString() != "inline_jwks" || !data.JwksURL.IsNull() || data.Jwks.ValueString() != `{"keys": [{"kty": "EC"}]}` {
		t.Errorf("got %+v", data)
	}
	flattenWorkloadIdentityProvider(&data, []byte(`{"id": "x", "keySource": "jwks_url", "jwksUrl": "https://ci.example.com/jwks", "jwks": null, "createdAt": "", "updatedAt": ""}`), &diags)
	if !data.Jwks.IsNull() || data.JwksURL.ValueString() != "https://ci.example.com/jwks" {
		t.Errorf("got %+v", data)
	}
}

func TestWorkloadIdentityProviderValidateConfig(t *testing.T) {
	t.Parallel()
	r := &WorkloadIdentityProviderResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	objectType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatal("object schema expected")
	}
	for _, tc := range []struct {
		name, source  string
		jwksURL, jwks any
		wantError     string
	}{
		{name: "issuer metadata", source: "issuer_metadata"},
		{name: "jwks url", source: "jwks_url", jwksURL: "https://ci.example.com/jwks"},
		{name: "inline", source: "inline_jwks", jwks: testWorkloadIdentityJwks},
		{name: "jwks url missing", source: "jwks_url", wantError: "jwks_url is required"},
		{name: "inline missing", source: "inline_jwks", wantError: "jwks is required"},
		{name: "jwks with metadata", source: "issuer_metadata", jwks: testWorkloadIdentityJwks, wantError: "jwks applies only"},
		{name: "url with inline", source: "inline_jwks", jwks: testWorkloadIdentityJwks, jwksURL: "https://ci.example.com/jwks", wantError: "jwks_url applies only"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			values := map[string]tftypes.Value{}
			for name, attrType := range objectType.AttributeTypes {
				values[name] = tftypes.NewValue(attrType, nil)
			}
			values["name"] = tftypes.NewValue(tftypes.String, "CI")
			values["issuer"] = tftypes.NewValue(tftypes.String, "https://ci.example.com")
			values["key_source"] = tftypes.NewValue(tftypes.String, tc.source)
			values["jwks_url"] = tftypes.NewValue(tftypes.String, tc.jwksURL)
			values["jwks"] = tftypes.NewValue(tftypes.String, tc.jwks)
			req := resource.ValidateConfigRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, values)}}
			var resp resource.ValidateConfigResponse
			r.ValidateConfig(context.Background(), req, &resp)
			got := fmt.Sprint(resp.Diagnostics)
			if tc.wantError == "" && resp.Diagnostics.HasError() || tc.wantError != "" && !strings.Contains(got, tc.wantError) {
				t.Errorf("diagnostics = %s, want %q", got, tc.wantError)
			}
		})
	}
}

func TestAccWorkloadIdentityProviderResource(t *testing.T) {
	if os.Getenv("TF_ACC") != "" {
		testAccPreCheck(t)
		testAccRequireEnterprise(t)
		if !testAccAPIVersionAtLeast(t, "1.6.0-rc.5") {
			t.Skip("Workload identity providers require API 1.6.0-rc.5")
		}
	}
	suffix := acctest.RandStringFromCharSet(8, acctest.CharSetAlphaNum)
	issuer := "https://tf-acc-" + strings.ToLower(suffix) + ".example.com"
	const name = "archestra_workload_identity_provider.test"
	const serviceAccountCredential = "archestra_service_account_federated_credential.by_provider" //nolint:gosec // G101 false positive: a Terraform resource address.
	const clientCredential = "archestra_oauth_client_federated_credential.any_agent"              //nolint:gosec // G101 false positive: a Terraform resource address.
	config := func(providerName, keys, admits string) string {
		return fmt.Sprintf(`resource "archestra_workload_identity_provider" "test" {
  name   = %[1]q
  issuer = %[2]q
  %[3]s
}
resource "archestra_service_account" "wip_parent" {
  name = "tf-wip-parent-%[5]s"
  role = "member"
}
resource "archestra_service_account_federated_credential" "by_provider" {
  service_account_id = archestra_service_account.wip_parent.id
  name               = "tf-wip"
  provider_id        = archestra_workload_identity_provider.test.id
  audience           = "https://archestra.example.com"
  subject            = "workload-1"
}
resource "archestra_oauth_client" "wip_parent" {
  name                     = "tf-wip-parent-%[5]s"
  scopes                   = ["llm:proxy"]
  include_future_providers = true
  provider_api_keys        = []
}
resource "archestra_oauth_client_federated_credential" "any_agent" {
  oauth_client_id  = archestra_oauth_client.wip_parent.id
  name             = "tf-wip"
  provider_id      = archestra_workload_identity_provider.test.id
  claim_conditions = { tenant = "tf-acc" }
  %[4]s
}`, providerName, issuer, keys, admits, suffix)
	}
	inline := fmt.Sprintf("key_source = \"inline_jwks\"\n  jwks = %q", testWorkloadIdentityJwks)
	jwksURL := `key_source = "jwks_url"
  jwks_url = "https://keys.example.com/jwks.json"`
	anyAgent := `admits = "any_agent"`
	oneWorkload := `audience = "https://archestra.example.com"
  subject  = "workload-2"`
	tfresource.Test(t, tfresource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []tfresource.TestStep{
		{Config: config("tf-acc-"+suffix, inline, anyAgent), ConfigStateChecks: []statecheck.StateCheck{
			statecheck.ExpectKnownValue(name, tfjsonpath.New("key_source"), knownvalue.StringExact("inline_jwks")),
			statecheck.ExpectKnownValue(serviceAccountCredential, tfjsonpath.New("issuer"), knownvalue.StringExact(issuer)),
			statecheck.CompareValuePairs(name, tfjsonpath.New("id"), serviceAccountCredential, tfjsonpath.New("provider_id"), compare.ValuesSame()),
			statecheck.ExpectKnownValue(clientCredential, tfjsonpath.New("admits"), knownvalue.StringExact("any_agent")),
			statecheck.ExpectKnownValue(clientCredential, tfjsonpath.New("audience"), knownvalue.Null()),
			statecheck.ExpectKnownValue(clientCredential, tfjsonpath.New("agent_count"), knownvalue.Int64Exact(0)),
		}},
		{ResourceName: name, ImportState: true, ImportStateVerify: true},
		{ResourceName: clientCredential, ImportState: true, ImportStateVerify: true},
		{Config: config("tf-acc-"+suffix+"-renamed", jwksURL, anyAgent), ConfigPlanChecks: tfresource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)}}, ConfigStateChecks: []statecheck.StateCheck{
			statecheck.ExpectKnownValue(name, tfjsonpath.New("jwks"), knownvalue.Null()),
			statecheck.ExpectKnownValue(name, tfjsonpath.New("jwks_url"), knownvalue.StringExact("https://keys.example.com/jwks.json")),
		}},
		// Removing admits returns the credential to one workload.
		{Config: config("tf-acc-"+suffix+"-renamed", jwksURL, oneWorkload), ConfigPlanChecks: tfresource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(clientCredential, plancheck.ResourceActionUpdate)}}, ConfigStateChecks: []statecheck.StateCheck{
			statecheck.ExpectKnownValue(clientCredential, tfjsonpath.New("admits"), knownvalue.StringExact("subject")),
			statecheck.ExpectKnownValue(clientCredential, tfjsonpath.New("subject"), knownvalue.StringExact("workload-2")),
		}},
		{Config: config("tf-acc-"+suffix+"-renamed", jwksURL, oneWorkload), ConfigPlanChecks: tfresource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}},
	}})
}
