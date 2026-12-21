package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// Default values for fields the schema declares as Computed + Default.
// Read flatteners materialize these when the API returns nil so import
// round-trips cleanly. Keep in sync with the matching `stringdefault` /
// `booldefault` calls in resource_identity_provider.go's Schema.
const (
	oidcMappingIDDefault = "sub"
	samlMappingIDDefault = "sub"
)

// identityProviderApiBody mirrors the wire shape of the identity-provider GET/CREATE/UPDATE
// responses. The generated client emits three structurally-identical anonymous
// structs (one per endpoint); a JSON roundtrip through this type lets one
// mapping function serve all three.
type identityProviderApiBody struct {
	ConfiguredSecretPaths []string `json:"configuredSecretPaths"`
	SsoLoginEnabled       bool     `json:"ssoLoginEnabled"`
	Id                    string   `json:"id"`
	ProviderId            string   `json:"providerId"`
	Domain                string   `json:"domain"`
	DomainVerified        *bool    `json:"domainVerified,omitempty"`
	Issuer                string   `json:"issuer"`
	OrganizationId        *string  `json:"organizationId,omitempty"`
	UserId                *string  `json:"userId,omitempty"`

	OidcConfig     *identityProviderApiOidc           `json:"oidcConfig,omitempty"`
	SamlConfig     *identityProviderApiSaml           `json:"samlConfig,omitempty"`
	RoleMapping    *identityProviderApiRoleMapping    `json:"roleMapping,omitempty"`
	TeamSyncConfig *identityProviderApiTeamSyncConfig `json:"teamSyncConfig,omitempty"`
}

type identityProviderApiOidc struct {
	Issuer                       string                             `json:"issuer"`
	DiscoveryEndpoint            string                             `json:"discoveryEndpoint"`
	ClientId                     string                             `json:"clientId"`
	ClientSecret                 *string                            `json:"clientSecret"`
	AuthorizationEndpoint        *string                            `json:"authorizationEndpoint,omitempty"`
	TokenEndpoint                *string                            `json:"tokenEndpoint,omitempty"`
	UserInfoEndpoint             *string                            `json:"userInfoEndpoint,omitempty"`
	JwksEndpoint                 *string                            `json:"jwksEndpoint,omitempty"`
	Scopes                       *[]string                          `json:"scopes,omitempty"`
	Pkce                         bool                               `json:"pkce"`
	OverrideUserInfo             *bool                              `json:"overrideUserInfo,omitempty"`
	SkipDiscovery                *bool                              `json:"skipDiscovery,omitempty"`
	EnableRpInitiatedLogout      *bool                              `json:"enableRpInitiatedLogout,omitempty"`
	Hd                           *string                            `json:"hd,omitempty"`
	TokenEndpointAuthentication  *string                            `json:"tokenEndpointAuthentication,omitempty"`
	Mapping                      *identityProviderApiOidcMapping    `json:"mapping,omitempty"`
	EnterpriseManagedCredentials *identityProviderApiEmcCredentials `json:"enterpriseManagedCredentials,omitempty"`
}

type identityProviderApiOidcMapping struct {
	Email         *string            `json:"email,omitempty"`
	EmailVerified *string            `json:"emailVerified,omitempty"`
	ExtraFields   *map[string]string `json:"extraFields,omitempty"`
	Id            *string            `json:"id,omitempty"`
	Image         *string            `json:"image,omitempty"`
	Name          *string            `json:"name,omitempty"`
}

type identityProviderApiEmcCredentials struct {
	ClientAssertionAudience     *string `json:"clientAssertionAudience,omitempty"`
	ClientId                    *string `json:"clientId,omitempty"`
	ClientSecret                *string `json:"clientSecret,omitempty"`
	ExchangeStrategy            *string `json:"exchangeStrategy,omitempty"`
	PrivateKeyId                *string `json:"privateKeyId,omitempty"`
	PrivateKeyPem               *string `json:"privateKeyPem,omitempty"`
	SubjectTokenType            *string `json:"subjectTokenType,omitempty"`
	TokenEndpoint               *string `json:"tokenEndpoint,omitempty"`
	TokenEndpointAuthentication *string `json:"tokenEndpointAuthentication,omitempty"`
}

type identityProviderApiSaml struct {
	Issuer               string                          `json:"issuer"`
	EntryPoint           string                          `json:"entryPoint"`
	CallbackUrl          string                          `json:"callbackUrl"`
	Cert                 string                          `json:"cert"`
	Audience             *string                         `json:"audience,omitempty"`
	DigestAlgorithm      *string                         `json:"digestAlgorithm,omitempty"`
	IdentifierFormat     *string                         `json:"identifierFormat,omitempty"`
	DecryptionPvk        *string                         `json:"decryptionPvk,omitempty"`
	PrivateKey           *string                         `json:"privateKey,omitempty"`
	SignatureAlgorithm   *string                         `json:"signatureAlgorithm,omitempty"`
	WantAssertionsSigned *bool                           `json:"wantAssertionsSigned,omitempty"`
	IdpMetadata          *identityProviderApiIdpMetadata `json:"idpMetadata,omitempty"`
	SpMetadata           *identityProviderApiSpMetadata  `json:"spMetadata,omitempty"`
	Mapping              *identityProviderApiSamlMapping `json:"mapping,omitempty"`
	AdditionalParams     *map[string]interface{}         `json:"additionalParams,omitempty"`
}

type identityProviderApiIdpMetadata struct {
	Cert                 *string                          `json:"cert,omitempty"`
	EncPrivateKey        *string                          `json:"encPrivateKey,omitempty"`
	EncPrivateKeyPass    *string                          `json:"encPrivateKeyPass,omitempty"`
	EntityID             *string                          `json:"entityID,omitempty"`
	EntityURL            *string                          `json:"entityURL,omitempty"`
	IsAssertionEncrypted *bool                            `json:"isAssertionEncrypted,omitempty"`
	Metadata             *string                          `json:"metadata,omitempty"`
	PrivateKey           *string                          `json:"privateKey,omitempty"`
	PrivateKeyPass       *string                          `json:"privateKeyPass,omitempty"`
	RedirectURL          *string                          `json:"redirectURL,omitempty"`
	SingleSignOnService  *[]identityProviderApiSsoService `json:"singleSignOnService,omitempty"`
}

type identityProviderApiSsoService struct {
	Binding  string `json:"binding"`
	Location string `json:"location"`
}

type identityProviderApiSpMetadata struct {
	Binding              *string `json:"binding,omitempty"`
	EncPrivateKey        *string `json:"encPrivateKey,omitempty"`
	EncPrivateKeyPass    *string `json:"encPrivateKeyPass,omitempty"`
	EntityID             *string `json:"entityID,omitempty"`
	IsAssertionEncrypted *bool   `json:"isAssertionEncrypted,omitempty"`
	Metadata             *string `json:"metadata,omitempty"`
	PrivateKey           *string `json:"privateKey,omitempty"`
	PrivateKeyPass       *string `json:"privateKeyPass,omitempty"`
}

type identityProviderApiSamlMapping struct {
	Email         *string            `json:"email,omitempty"`
	EmailVerified *string            `json:"emailVerified,omitempty"`
	ExtraFields   *map[string]string `json:"extraFields,omitempty"`
	FirstName     *string            `json:"firstName,omitempty"`
	Id            *string            `json:"id,omitempty"`
	LastName      *string            `json:"lastName,omitempty"`
	Name          *string            `json:"name,omitempty"`
}

type identityProviderApiRoleMapping struct {
	DefaultRole  *string                        `json:"defaultRole,omitempty"`
	SkipRoleSync *bool                          `json:"skipRoleSync,omitempty"`
	StrictMode   *bool                          `json:"strictMode,omitempty"`
	Rules        *[]identityProviderApiRoleRule `json:"rules,omitempty"`
}

type identityProviderApiRoleRule struct {
	Expression string `json:"expression"`
	Role       string `json:"role"`
}

type identityProviderApiTeamSyncConfig struct {
	Enabled          *bool   `json:"enabled,omitempty"`
	GroupsExpression *string `json:"groupsExpression,omitempty"`
}

// mapIdentityProviderResponse populates `target` from the API response body.
//
// `populateRoleMapping` and `populateTeamSync` gate those two blocks
// independently. Backend zod for both is `.optional()` (not `.nullable()`),
// matched by OmitOnNull on the send side — so dropping the block from HCL is
// a no-op server-side. If we pulled them back into state regardless, refresh
// after such an HCL change would surface a phantom "remove this block" plan.
// Caller passes `true` only when the user already manages the block (in plan
// or in state) or during import.
func mapIdentityProviderResponse(rawBody any, target *IdentityProviderResourceModel, populateRoleMapping, populateTeamSync bool) error {
	raw, err := json.Marshal(rawBody)
	if err != nil {
		return fmt.Errorf("marshal identity provider response: %w", err)
	}
	var api identityProviderApiBody
	if err := json.Unmarshal(raw, &api); err != nil {
		return fmt.Errorf("unmarshal identity provider response: %w", err)
	}

	prior := *target
	secretPaths := make([]attr.Value, 0, len(api.ConfiguredSecretPaths))
	for _, path := range api.ConfiguredSecretPaths {
		secretPaths = append(secretPaths, types.StringValue(path))
	}
	target.ConfiguredSecretPaths = types.SetValueMust(types.StringType, secretPaths)
	target.SsoLoginEnabled = types.BoolValue(api.SsoLoginEnabled)
	target.ID = types.StringValue(api.Id)
	target.ProviderID = types.StringValue(api.ProviderId)
	target.Domain = types.StringValue(api.Domain)
	target.Issuer = types.StringValue(api.Issuer)
	target.DomainVerified = boolValueOrNull(api.DomainVerified)
	target.OrganizationID = stringValueOrNull(api.OrganizationId)
	target.UserID = stringValueOrNull(api.UserId)

	if api.OidcConfig != nil {
		target.OidcConfig = mapIdentityProviderOidcConfig(api.OidcConfig)
	} else {
		target.OidcConfig = nil
	}

	if api.SamlConfig != nil {
		keepSP := prior.SamlConfig != nil && prior.SamlConfig.SpMetadata != nil
		for _, path := range api.ConfiguredSecretPaths {
			if strings.HasPrefix(path, "samlConfig.spMetadata.") {
				keepSP = true
			}
		}
		target.SamlConfig = mapIdentityProviderSamlConfig(api.SamlConfig, keepSP)
	} else {
		target.SamlConfig = nil
	}

	if populateRoleMapping && api.RoleMapping != nil {
		target.RoleMapping = mapIdentityProviderRoleMapping(api.RoleMapping)
	} else if populateRoleMapping {
		target.RoleMapping = nil
	}
	// else: leave target.RoleMapping untouched (user didn't opt into managing it)

	if populateTeamSync && api.TeamSyncConfig != nil {
		target.TeamSyncConfig = mapIdentityProviderTeamSyncConfig(api.TeamSyncConfig)
	} else if populateTeamSync {
		target.TeamSyncConfig = nil
	}
	// else: same rationale as RoleMapping above.

	// The API returns secret presence, never secret values. Preserve only a
	// configured secret's prior value; importing cannot recover its plaintext.
	for _, path := range api.ConfiguredSecretPaths {
		fields, ok := identitySecretFields[path]
		if !ok {
			continue
		}
		old := identitySecretField(&prior, fields)
		next := identitySecretField(target, fields)
		if old != nil && next != nil && !old.IsUnknown() {
			*next = *old
		}
	}

	return nil
}

func mapIdentityProviderOidcConfig(o *identityProviderApiOidc) *OidcConfigModel {
	out := &OidcConfigModel{
		Issuer:                types.StringValue(o.Issuer),
		DiscoveryEndpoint:     types.StringValue(o.DiscoveryEndpoint),
		ClientID:              types.StringValue(o.ClientId),
		ClientSecret:          stringValueOrNull(o.ClientSecret),
		Pkce:                  types.BoolValue(o.Pkce),
		AuthorizationEndpoint: stringValueOrNull(o.AuthorizationEndpoint),
		TokenEndpoint:         stringValueOrNull(o.TokenEndpoint),
		UserInfoEndpoint:      stringValueOrNull(o.UserInfoEndpoint),
		JwksEndpoint:          stringValueOrNull(o.JwksEndpoint),
		// override_user_info / skip_discovery / enable_rp_initiated_logout:
		// API field is `*bool, omitempty` and may be absent. Schema declares
		// `Default: booldefault.StaticBool(false)` for each — materialize
		// that here so import round-trips against the Default plan modifier.
		// Keep these literals in sync with the Schema declaration.
		OverrideUserInfo:            boolValueOrDefault(o.OverrideUserInfo, false),
		SkipDiscovery:               boolValueOrDefault(o.SkipDiscovery, false),
		EnableRpInitiatedLogout:     boolValueOrDefault(o.EnableRpInitiatedLogout, false),
		Hd:                          stringValueOrNull(o.Hd),
		TokenEndpointAuthentication: stringValueOrNull(o.TokenEndpointAuthentication),
	}
	if o.Scopes != nil {
		scopes := make([]types.String, len(*o.Scopes))
		for i, s := range *o.Scopes {
			scopes[i] = types.StringValue(s)
		}
		out.Scopes = scopes
	}
	if o.Mapping != nil {
		out.Mapping = &OidcMappingModel{
			Email:         stringValueOrNull(o.Mapping.Email),
			EmailVerified: stringValueOrNull(o.Mapping.EmailVerified),
			ExtraFields:   mapStringToTypes(o.Mapping.ExtraFields),
			ID:            stringValueOrDefault(o.Mapping.Id, oidcMappingIDDefault),
			Image:         stringValueOrNull(o.Mapping.Image),
			Name:          stringValueOrNull(o.Mapping.Name),
		}
	}
	if o.EnterpriseManagedCredentials != nil {
		c := o.EnterpriseManagedCredentials
		out.EnterpriseManagedCredentials = &EnterpriseManagedCredentialsModel{
			ExchangeStrategy:            stringValueOrNull(c.ExchangeStrategy),
			ClientID:                    stringValueOrNull(c.ClientId),
			ClientSecret:                stringValueOrNull(c.ClientSecret),
			TokenEndpoint:               stringValueOrNull(c.TokenEndpoint),
			TokenEndpointAuthentication: stringValueOrNull(c.TokenEndpointAuthentication),
			PrivateKeyPem:               stringValueOrNull(c.PrivateKeyPem),
			PrivateKeyID:                stringValueOrNull(c.PrivateKeyId),
			ClientAssertionAudience:     stringValueOrNull(c.ClientAssertionAudience),
			SubjectTokenType:            stringValueOrNull(c.SubjectTokenType),
		}
	}
	return out
}

func mapIdentityProviderSamlConfig(s *identityProviderApiSaml, keepSP bool) *SamlConfigModel {
	out := &SamlConfigModel{
		Issuer:               types.StringValue(s.Issuer),
		EntryPoint:           types.StringValue(s.EntryPoint),
		CallbackURL:          types.StringValue(s.CallbackUrl),
		Cert:                 types.StringValue(s.Cert),
		Audience:             stringValueOrNull(s.Audience),
		DigestAlgorithm:      stringValueOrNull(s.DigestAlgorithm),
		IdentifierFormat:     stringValueOrNull(s.IdentifierFormat),
		DecryptionPvk:        stringValueOrNull(s.DecryptionPvk),
		PrivateKey:           stringValueOrNull(s.PrivateKey),
		SignatureAlgorithm:   stringValueOrNull(s.SignatureAlgorithm),
		WantAssertionsSigned: boolValueOrNull(s.WantAssertionsSigned),
		AdditionalParams:     encodeAdditionalParams(s.AdditionalParams),
	}
	if s.IdpMetadata != nil {
		idp := s.IdpMetadata
		out.IdpMetadata = &SamlIdpMetadata{
			Cert:                 stringValueOrNull(idp.Cert),
			EncPrivateKey:        stringValueOrNull(idp.EncPrivateKey),
			EncPrivateKeyPass:    stringValueOrNull(idp.EncPrivateKeyPass),
			EntityID:             stringValueOrNull(idp.EntityID),
			EntityURL:            stringValueOrNull(idp.EntityURL),
			IsAssertionEncrypted: boolValueOrNull(idp.IsAssertionEncrypted),
			Metadata:             stringValueOrNull(idp.Metadata),
			PrivateKey:           stringValueOrNull(idp.PrivateKey),
			PrivateKeyPass:       stringValueOrNull(idp.PrivateKeyPass),
			RedirectURL:          stringValueOrNull(idp.RedirectURL),
		}
		if idp.SingleSignOnService != nil {
			services := make([]SsoService, len(*idp.SingleSignOnService))
			for i, svc := range *idp.SingleSignOnService {
				services[i] = SsoService{
					Binding:  types.StringValue(svc.Binding),
					Location: types.StringValue(svc.Location),
				}
			}
			out.IdpMetadata.SingleSignOnService = services
		}
	}
	if s.SpMetadata != nil && (keepSP || s.SpMetadata.Metadata != nil || s.SpMetadata.EntityID != nil) {
		sp := s.SpMetadata
		out.SpMetadata = &SamlSpMetadata{
			Binding:              stringValueOrNull(sp.Binding),
			EncPrivateKey:        stringValueOrNull(sp.EncPrivateKey),
			EncPrivateKeyPass:    stringValueOrNull(sp.EncPrivateKeyPass),
			EntityID:             stringValueOrNull(sp.EntityID),
			IsAssertionEncrypted: boolValueOrNull(sp.IsAssertionEncrypted),
			Metadata:             stringValueOrNull(sp.Metadata),
			PrivateKey:           stringValueOrNull(sp.PrivateKey),
			PrivateKeyPass:       stringValueOrNull(sp.PrivateKeyPass),
		}
	}
	if s.Mapping != nil {
		out.Mapping = &SamlMappingModel{
			Email:         stringValueOrNull(s.Mapping.Email),
			EmailVerified: stringValueOrNull(s.Mapping.EmailVerified),
			ExtraFields:   mapStringToTypes(s.Mapping.ExtraFields),
			FirstName:     stringValueOrNull(s.Mapping.FirstName),
			ID:            stringValueOrDefault(s.Mapping.Id, samlMappingIDDefault),
			LastName:      stringValueOrNull(s.Mapping.LastName),
			Name:          stringValueOrNull(s.Mapping.Name),
		}
	}
	return out
}

func mapIdentityProviderRoleMapping(r *identityProviderApiRoleMapping) *RoleMappingModel {
	out := &RoleMappingModel{
		DefaultRole:  stringValueOrNull(r.DefaultRole),
		SkipRoleSync: boolValueOrNull(r.SkipRoleSync),
		StrictMode:   boolValueOrNull(r.StrictMode),
	}
	if r.Rules != nil {
		rules := make([]RoleRuleModel, len(*r.Rules))
		for i, rule := range *r.Rules {
			rules[i] = RoleRuleModel{
				Expression: types.StringValue(rule.Expression),
				Role:       types.StringValue(rule.Role),
			}
		}
		out.Rules = rules
	}
	return out
}

func mapIdentityProviderTeamSyncConfig(t *identityProviderApiTeamSyncConfig) *TeamSyncConfigModel {
	return &TeamSyncConfigModel{
		Enabled:          boolValueOrNull(t.Enabled),
		GroupsExpression: stringValueOrNull(t.GroupsExpression),
	}
}

// Keep this list aligned with Archestra's IDENTITY_PROVIDER_SECRET_PATHS.
var identitySecretFields = map[string][]string{
	"oidcConfig.clientSecret":                               {"OidcConfig", "ClientSecret"},
	"oidcConfig.enterpriseManagedCredentials.clientSecret":  {"OidcConfig", "EnterpriseManagedCredentials", "ClientSecret"},
	"oidcConfig.enterpriseManagedCredentials.privateKeyPem": {"OidcConfig", "EnterpriseManagedCredentials", "PrivateKeyPem"},
	"samlConfig.privateKey":                                 {"SamlConfig", "PrivateKey"},
	"samlConfig.decryptionPvk":                              {"SamlConfig", "DecryptionPvk"},
	"samlConfig.spMetadata.privateKey":                      {"SamlConfig", "SpMetadata", "PrivateKey"},
	"samlConfig.spMetadata.privateKeyPass":                  {"SamlConfig", "SpMetadata", "PrivateKeyPass"},
	"samlConfig.spMetadata.encPrivateKey":                   {"SamlConfig", "SpMetadata", "EncPrivateKey"},
	"samlConfig.spMetadata.encPrivateKeyPass":               {"SamlConfig", "SpMetadata", "EncPrivateKeyPass"},
	"samlConfig.idpMetadata.privateKey":                     {"SamlConfig", "IdpMetadata", "PrivateKey"},
	"samlConfig.idpMetadata.privateKeyPass":                 {"SamlConfig", "IdpMetadata", "PrivateKeyPass"},
	"samlConfig.idpMetadata.encPrivateKey":                  {"SamlConfig", "IdpMetadata", "EncPrivateKey"},
	"samlConfig.idpMetadata.encPrivateKeyPass":              {"SamlConfig", "IdpMetadata", "EncPrivateKeyPass"},
}

func identitySecretField(model *IdentityProviderResourceModel, path []string) *types.String {
	value := reflect.ValueOf(model)
	for _, name := range path {
		if value.Kind() == reflect.Pointer {
			if value.IsNil() {
				return nil
			}
			value = value.Elem()
		}
		if value.Kind() != reflect.Struct {
			return nil
		}
		value = value.FieldByName(name)
		if !value.IsValid() {
			return nil
		}
	}
	if !value.CanAddr() {
		return nil
	}
	field, _ := value.Addr().Interface().(*types.String)
	return field
}

// identityProviderWriteOnly maps each secret path the API reports in
// configuredSecretPaths to its write-only attribute.
var identityProviderWriteOnly = func() []struct {
	secretPath string
	attribute  path.Path
} {
	oidc, emc := path.Root("oidc_config"), path.Root("oidc_config").AtName("enterprise_managed_credentials")
	saml := path.Root("saml_config")
	idp, sp := saml.AtName("idp_metadata"), saml.AtName("sp_metadata")
	return []struct {
		secretPath string
		attribute  path.Path
	}{
		{"oidcConfig.clientSecret", oidc.AtName("client_secret_wo")},
		{"oidcConfig.enterpriseManagedCredentials.clientSecret", emc.AtName("client_secret_wo")},
		{"oidcConfig.enterpriseManagedCredentials.privateKeyPem", emc.AtName("private_key_pem_wo")},
		{"samlConfig.privateKey", saml.AtName("private_key_wo")},
		{"samlConfig.decryptionPvk", saml.AtName("decryption_pvk_wo")},
		{"samlConfig.spMetadata.privateKey", sp.AtName("private_key_wo")},
		{"samlConfig.spMetadata.privateKeyPass", sp.AtName("private_key_pass_wo")},
		{"samlConfig.spMetadata.encPrivateKey", sp.AtName("enc_private_key_wo")},
		{"samlConfig.spMetadata.encPrivateKeyPass", sp.AtName("enc_private_key_pass_wo")},
		{"samlConfig.idpMetadata.privateKey", idp.AtName("private_key_wo")},
		{"samlConfig.idpMetadata.privateKeyPass", idp.AtName("private_key_pass_wo")},
		{"samlConfig.idpMetadata.encPrivateKey", idp.AtName("enc_private_key_wo")},
		{"samlConfig.idpMetadata.encPrivateKeyPass", idp.AtName("enc_private_key_pass_wo")},
	}
}()

func identityProviderWriteOnlyPaths() []path.Expression {
	paths := make([]path.Expression, 0, len(identityProviderWriteOnly))
	for _, secret := range identityProviderWriteOnly {
		paths = append(paths, secret.attribute.Expression())
	}
	return paths
}

// addIdentityProviderWriteOnly adds the configured write-only secrets to the
// patch and returns their secret paths. The API stores each config as a whole,
// so a config that gets a secret is sent in full; the API keeps the stored
// secrets a config leaves out.
func addIdentityProviderWriteOnly(ctx context.Context, patch map[string]any, plan tftypes.Value, config tfsdk.Config, diags *diag.Diagnostics) []string {
	var sent []string
	for _, secret := range identityProviderWriteOnly {
		value, ok := configString(ctx, config, secret.attribute, diags)
		if !ok {
			continue
		}
		segments := strings.Split(secret.secretPath, ".")
		root := segments[0]
		if _, has := patch[root].(map[string]any); !has {
			for _, spec := range identityProviderAttrSpec {
				if spec.JSONName == root {
					full := MergePatch(ctx, plan, tftypes.NewValue(plan.Type(), nil), []AttrSpec{spec}, diags)
					patch[root] = full[root]
				}
			}
		}
		node, _ := patch[root].(map[string]any)
		if node == nil {
			continue
		}
		for _, segment := range segments[1 : len(segments)-1] {
			child, _ := node[segment].(map[string]any)
			if child == nil {
				child = map[string]any{}
				node[segment] = child
			}
			node = child
		}
		node[segments[len(segments)-1]] = value
		sent = append(sent, secret.secretPath)
	}
	return sent
}
