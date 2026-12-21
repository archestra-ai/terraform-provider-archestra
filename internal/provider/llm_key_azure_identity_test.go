package provider

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	testTenantID = "11111111-1111-4111-8111-111111111111"
	testClientID = "22222222-2222-4222-8222-222222222222"
)

func azureIdentityObject(t *testing.T, tenant, client, subscription types.String) types.Object {
	t.Helper()
	object, diags := types.ObjectValue(azureIdentityAttrTypes, map[string]attr.Value{"tenant_id": tenant, "client_id": client, "subscription_id": subscription})
	if diags.HasError() {
		t.Fatal(diags)
	}
	return object
}

func TestAzureIdentityValidationMirrorsAPIRefusals(t *testing.T) {
	identity := azureIdentityObject(t, types.StringValue(testTenantID), types.StringNull(), types.StringNull())
	empty := azureIdentityObject(t, types.StringNull(), types.StringNull(), types.StringNull())
	for _, tc := range []struct {
		name     string
		data     LLMProviderApiKeyResourceModel
		wantFail bool
	}{
		{"keyless azure", LLMProviderApiKeyResourceModel{LLMProvider: types.StringValue("azure"), ApiKey: types.StringNull(), AzureIdentity: identity}, false},
		{"unset", LLMProviderApiKeyResourceModel{LLMProvider: types.StringValue("openai"), ApiKey: types.StringValue("k"), AzureIdentity: types.ObjectNull(azureIdentityAttrTypes)}, false},
		{"other provider", LLMProviderApiKeyResourceModel{LLMProvider: types.StringValue("openai"), ApiKey: types.StringNull(), AzureIdentity: identity}, true},
		{"with api key", LLMProviderApiKeyResourceModel{LLMProvider: types.StringValue("azure"), ApiKey: types.StringValue("k"), AzureIdentity: identity}, true},
		{"empty identity", LLMProviderApiKeyResourceModel{LLMProvider: types.StringValue("azure"), ApiKey: types.StringNull(), AzureIdentity: empty}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var diags diag.Diagnostics
			validateAzureIdentity(&tc.data, &diags)
			if diags.HasError() != tc.wantFail {
				t.Fatalf("validation error = %v, want %v: %v", diags.HasError(), tc.wantFail, diags)
			}
		})
	}
}

func TestAzureIdentityFlattenKeepsConfiguredSpellingAndNullsEmpty(t *testing.T) {
	tenant := uuid.MustParse(testTenantID)
	prior := azureIdentityObject(t, types.StringValue("11111111-1111-4111-8111-111111111111"), types.StringNull(), types.StringNull())
	var diags diag.Diagnostics
	got := flattenAzureIdentity(prior, &azureIdentityWire{TenantId: &tenant}, &diags)
	if diags.HasError() || !got.Equal(prior) {
		t.Fatalf("unexpected identity %v: %v", got, diags)
	}

	mixedCase := azureIdentityObject(t, types.StringValue("AAAAAAAA-1111-4111-8111-111111111111"), types.StringNull(), types.StringNull())
	lower := uuid.MustParse("aaaaaaaa-1111-4111-8111-111111111111")
	got = flattenAzureIdentity(mixedCase, &azureIdentityWire{TenantId: &lower}, &diags)
	if !got.Equal(mixedCase) {
		t.Fatalf("canonical lowercase response replaced the configured spelling: %v", got)
	}

	if !flattenAzureIdentity(prior, nil, &diags).IsNull() || !flattenAzureIdentity(prior, &azureIdentityWire{}, &diags).IsNull() {
		t.Fatal("an absent or empty identity must read as null")
	}
}

func TestAzureIdentityMergePatch(t *testing.T) {
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	(&LLMProviderApiKeyResource{}).Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	state := func(identity types.Object) tftypes.Value {
		t.Helper()
		s := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil)}
		if diags := s.Set(ctx, &LLMProviderApiKeyResourceModel{
			Name: types.StringValue("k"), LLMProvider: types.StringValue("azure"), AzureIdentity: identity,
			InitialGrants: types.SetNull(permissionGrantObjectType), ExtraHeaders: types.MapNull(types.StringType), ExtraHeadersWO: types.MapNull(types.StringType), VertexAiSettings: types.ObjectNull(vertexAiSettingsAttrTypes),
		}); diags.HasError() {
			t.Fatal(diags)
		}
		return s.Raw
	}
	identity := azureIdentityObject(t, types.StringValue(testTenantID), types.StringValue(testClientID), types.StringNull())
	unset := state(types.ObjectNull(azureIdentityAttrTypes))
	set := state(identity)

	var diags diag.Diagnostics
	created := MergePatch(ctx, set, tftypes.NewValue(set.Type(), nil), llmProviderApiKeyAttrSpec, &diags)
	encoded, _ := json.Marshal(created["azureIdentity"])
	if string(encoded) != `{"clientId":"`+testClientID+`","tenantId":"`+testTenantID+`"}` {
		t.Fatalf("create sent %s", encoded)
	}
	if _, sent := MergePatch(ctx, unset, tftypes.NewValue(unset.Type(), nil), llmProviderApiKeyAttrSpec, &diags)["azureIdentity"]; sent {
		t.Fatal("an unset identity must not be sent on create")
	}
	cleared := MergePatch(ctx, unset, set, llmProviderApiKeyAttrSpec, &diags)
	if value, sent := cleared["azureIdentity"]; !sent || value != nil {
		t.Fatal("removing the identity must send null to clear it")
	}
	if diags.HasError() {
		t.Fatal(diags)
	}
}
