package provider

import (
	"encoding/json"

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

// federatedCredentialFromList returns one credential from a list response as
// the API sent it. Re-encoding the generated item would turn fields an older
// release omits into zero values instead of null.
func federatedCredentialFromList(body []byte, id string) (json.RawMessage, bool, error) {
	var items []json.RawMessage
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, false, err
	}
	for _, item := range items {
		var key struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(item, &key); err != nil {
			return nil, false, err
		}
		if key.ID == id {
			return item, true, nil
		}
	}
	return nil, false, nil
}
