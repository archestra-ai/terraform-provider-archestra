package provider

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// The identity is one JSON column; the API replaces it whole and null clears it.
var azureIdentityAttrSpec = AttrSpec{
	TFName: "azure_identity", JSONName: "azureIdentity", Kind: AtomicObject,
	Children: []AttrSpec{
		{TFName: "tenant_id", JSONName: "tenantId", Kind: Scalar},
		{TFName: "client_id", JSONName: "clientId", Kind: Scalar},
		{TFName: "subscription_id", JSONName: "subscriptionId", Kind: Scalar},
	},
}

var azureIdentityAttrTypes = map[string]attr.Type{
	"tenant_id":       types.StringType,
	"client_id":       types.StringType,
	"subscription_id": types.StringType,
}

func azureIdentityUUIDAttribute(description string) schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		MarkdownDescription: description,
		Validators:          []validator.String{stringvalidator.RegexMatches(uuidRegexp, "must be a UUID")},
	}
}

func azureIdentitySchemaAttribute() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		MarkdownDescription: "Microsoft Entra identity a keyless Azure AI Foundry connection signs in as. Requires `llm_provider = \"azure\"` and no `api_key`; a value left out comes from the deployment's own identity.",
		Attributes: map[string]schema.Attribute{
			"tenant_id":       azureIdentityUUIDAttribute("Directory (tenant) ID of the Foundry resource's tenant."),
			"client_id":       azureIdentityUUIDAttribute("Client ID of the managed identity or app registration to sign in as."),
			"subscription_id": azureIdentityUUIDAttribute("Subscription that deployment discovery is limited to."),
		},
	}
}

// validateAzureIdentity mirrors the API's refusals. An identity naming no
// value is stored as null, so it would never converge.
func validateAzureIdentity(data *LLMProviderApiKeyResourceModel, diags *diag.Diagnostics) {
	if data.AzureIdentity.IsNull() || data.AzureIdentity.IsUnknown() {
		return
	}
	attribute := path.Root("azure_identity")
	empty := true
	for _, value := range data.AzureIdentity.Attributes() {
		if !value.IsNull() {
			empty = false
		}
	}
	if empty {
		diags.AddAttributeError(attribute, "Empty Azure Identity", "Set at least one of tenant_id, client_id or subscription_id, or remove azure_identity.")
	}
	if !data.LLMProvider.IsUnknown() && data.LLMProvider.ValueString() != "azure" {
		diags.AddAttributeError(attribute, "Invalid Credential Provider", "azure_identity requires llm_provider = azure.")
	}
	if !data.ApiKey.IsNull() || !data.ApiKeyWO.IsNull() {
		diags.AddAttributeError(attribute, "Conflicting Credentials", "azure_identity signs in with Microsoft Entra ID and cannot be combined with api_key.")
	}
}

type azureIdentityWire = struct {
	ClientId       *openapi_types.UUID `json:"clientId,omitempty"`
	SubscriptionId *openapi_types.UUID `json:"subscriptionId,omitempty"`
	TenantId       *openapi_types.UUID `json:"tenantId,omitempty"`
}

// flattenAzureIdentity keeps the configured spelling of a UUID the API
// returns in canonical lowercase.
func flattenAzureIdentity(prior types.Object, wire *azureIdentityWire, diags *diag.Diagnostics) types.Object {
	if wire == nil || (wire.TenantId == nil && wire.ClientId == nil && wire.SubscriptionId == nil) {
		return types.ObjectNull(azureIdentityAttrTypes)
	}
	priorValues := map[string]attr.Value{}
	if !prior.IsNull() && !prior.IsUnknown() {
		priorValues = prior.Attributes()
	}
	value := func(name string, id *openapi_types.UUID) attr.Value {
		if id == nil {
			return types.StringNull()
		}
		observed := id.String()
		if old, ok := priorValues[name].(types.String); ok && !old.IsNull() && !old.IsUnknown() && strings.EqualFold(old.ValueString(), observed) {
			return old
		}
		return types.StringValue(observed)
	}
	object, ds := types.ObjectValue(azureIdentityAttrTypes, map[string]attr.Value{
		"tenant_id":       value("tenant_id", wire.TenantId),
		"client_id":       value("client_id", wire.ClientId),
		"subscription_id": value("subscription_id", wire.SubscriptionId),
	})
	diags.Append(ds...)
	return object
}
