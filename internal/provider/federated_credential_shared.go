package provider

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// A federated credential names its provider by ID or by issuer, and the API
// answers with both, so each is Optional+Computed and exactly one is configured.
func federatedCredentialProviderIDAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		Computed:            true,
		Validators:          []validator.String{stringvalidator.ExactlyOneOf(path.MatchRoot("issuer"))},
		MarkdownDescription: "`archestra_workload_identity_provider` whose tokens the credential trusts. Set this or `issuer`.",
	}
}

func federatedCredentialIssuerAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		Computed:            true,
		MarkdownDescription: "OIDC issuer URL, exactly as the token's `iss` claim carries it (for GitHub Actions, `https://token.actions.githubusercontent.com`). Set this or `provider_id`.",
	}
}
