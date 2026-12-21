package provider

import (
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The settings are one JSON column; the API replaces them whole and null clears them.
var vertexAiSettingsAttrSpec = AttrSpec{
	TFName: "vertex_ai_settings", JSONName: "vertexAiSettings", Kind: AtomicObject,
	Children: []AttrSpec{
		{TFName: "project", JSONName: "project", Kind: Scalar},
		{TFName: "location", JSONName: "location", Kind: Scalar},
		{TFName: "workload_identity_provider", JSONName: "workloadIdentityProvider", Kind: Scalar},
		{TFName: "service_account", JSONName: "serviceAccount", Kind: Scalar},
	},
}

var vertexAiSettingsAttrTypes = map[string]attr.Type{
	"project":                    types.StringType,
	"location":                   types.StringType,
	"workload_identity_provider": types.StringType,
	"service_account":            types.StringType,
}

// Patterns match the API's, so a typo fails at plan time.
var (
	vertexAiProjectRegexp                  = regexp.MustCompile(`^(?:[a-z][a-z0-9.-]*:)?[a-z][a-z0-9-]{4,28}[a-z0-9]$`)
	vertexAiLocationRegexp                 = regexp.MustCompile(`^[a-z][a-z0-9-]{0,38}[a-z0-9]$`)
	vertexAiWorkloadIdentityProviderRegexp = regexp.MustCompile(`^(?://iam\.googleapis\.com/)?projects/[0-9]{1,20}/locations/global/workloadIdentityPools/[a-z0-9-]{4,32}/providers/[a-z0-9-]{4,32}$`)
	vertexAiServiceAccountRegexp           = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}@[a-z0-9][a-z0-9.-]*\.gserviceaccount\.com$`)
)

func vertexAiSettingsStringAttribute(description string, pattern *regexp.Regexp, message string) schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		MarkdownDescription: description,
		Validators:          []validator.String{stringvalidator.RegexMatches(pattern, message)},
	}
}

func vertexAiSettingsSchemaAttribute() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		MarkdownDescription: "Google Cloud project, location and Workload Identity Federation settings of a keyless Gemini connection on Vertex AI. Requires `llm_provider = \"gemini\"`, no `api_key` and a deployment that runs Gemini on Vertex AI; a value left out comes from the deployment's own settings.",
		Attributes: map[string]schema.Attribute{
			"project":                    vertexAiSettingsStringAttribute("Google Cloud project the connection's requests run in and bill to.", vertexAiProjectRegexp, "must be a Google Cloud project ID"),
			"location":                   vertexAiSettingsStringAttribute("Vertex AI location, such as `us-central1` or `global`.", vertexAiLocationRegexp, "must be a Vertex AI location"),
			"workload_identity_provider": vertexAiSettingsStringAttribute("Full resource name of the workload identity pool provider to sign in through.", vertexAiWorkloadIdentityProviderRegexp, "must be //iam.googleapis.com/projects/<number>/locations/global/workloadIdentityPools/<pool>/providers/<provider>"),
			"service_account":            vertexAiSettingsStringAttribute("Service account email the federated identity impersonates. Requires `workload_identity_provider`.", vertexAiServiceAccountRegexp, "must be a service account email"),
		},
	}
}

// validateVertexAiSettings mirrors the API's refusals. Settings naming no
// value are stored as null, so they would never converge.
func validateVertexAiSettings(data *LLMProviderApiKeyResourceModel, diags *diag.Diagnostics) {
	if data.VertexAiSettings.IsNull() || data.VertexAiSettings.IsUnknown() {
		return
	}
	attribute := path.Root("vertex_ai_settings")
	values := data.VertexAiSettings.Attributes()
	empty := true
	for _, value := range values {
		if !value.IsNull() {
			empty = false
		}
	}
	if empty {
		diags.AddAttributeError(attribute, "Empty Vertex AI Settings", "Set at least one of project, location, workload_identity_provider or service_account, or remove vertex_ai_settings.")
	}
	if !values["service_account"].IsNull() && values["workload_identity_provider"].IsNull() {
		diags.AddAttributeError(attribute.AtName("service_account"), "Missing Workload Identity Provider", "A service account to impersonate needs workload_identity_provider.")
	}
	if !data.LLMProvider.IsUnknown() && data.LLMProvider.ValueString() != "gemini" {
		diags.AddAttributeError(attribute, "Invalid Credential Provider", "vertex_ai_settings requires llm_provider = gemini.")
	}
	if !data.ApiKey.IsNull() || !data.ApiKeyWO.IsNull() {
		diags.AddAttributeError(attribute, "Conflicting Credentials", "vertex_ai_settings signs in with Google Cloud credentials and cannot be combined with api_key.")
	}
}

type vertexAiSettingsWire = struct {
	Location                 *string `json:"location,omitempty"`
	Project                  *string `json:"project,omitempty"`
	ServiceAccount           *string `json:"serviceAccount,omitempty"`
	WorkloadIdentityProvider *string `json:"workloadIdentityProvider,omitempty"`
}

func flattenVertexAiSettings(wire *vertexAiSettingsWire, diags *diag.Diagnostics) types.Object {
	if wire == nil || (wire.Project == nil && wire.Location == nil && wire.WorkloadIdentityProvider == nil && wire.ServiceAccount == nil) {
		return types.ObjectNull(vertexAiSettingsAttrTypes)
	}
	object, ds := types.ObjectValue(vertexAiSettingsAttrTypes, map[string]attr.Value{
		"project":                    types.StringPointerValue(wire.Project),
		"location":                   types.StringPointerValue(wire.Location),
		"workload_identity_provider": types.StringPointerValue(wire.WorkloadIdentityProvider),
		"service_account":            types.StringPointerValue(wire.ServiceAccount),
	})
	diags.Append(ds...)
	return object
}
