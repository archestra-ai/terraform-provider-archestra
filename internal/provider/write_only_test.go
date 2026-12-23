package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// writeOnlyAttributes lists every write-only attribute, by resource, as a dotted
// path through nested attributes and blocks.
var writeOnlyAttributes = map[string][]string{
	"archestra_blob_provider":           {"credentials_wo"},
	"archestra_chatops_ms_teams":        {"app_secret_wo"},
	"archestra_chatops_slack":           {"app_level_token_wo", "bot_token_wo", "signing_secret_wo"},
	"archestra_chatops_slack_agent_bot": {"app_level_token_wo", "bot_token_wo", "signing_secret_wo"},
	"archestra_chatops_telegram":        {"bot_token_wo"},
	"archestra_credential":              {"organization_value_wo"},
	"archestra_github_app":              {"private_key_wo"},
	"archestra_github_pat":              {"token_wo"},
	"archestra_identity_provider": {
		"oidc_config.client_secret_wo",
		"oidc_config.enterprise_managed_credentials.client_secret_wo",
		"oidc_config.enterprise_managed_credentials.private_key_pem_wo",
		"saml_config.decryption_pvk_wo",
		"saml_config.idp_metadata.enc_private_key_pass_wo",
		"saml_config.idp_metadata.enc_private_key_wo",
		"saml_config.idp_metadata.private_key_pass_wo",
		"saml_config.idp_metadata.private_key_wo",
		"saml_config.private_key_wo",
		"saml_config.sp_metadata.enc_private_key_pass_wo",
		"saml_config.sp_metadata.enc_private_key_wo",
		"saml_config.sp_metadata.private_key_pass_wo",
		"saml_config.sp_metadata.private_key_wo",
	},
	"archestra_knowledge_connector": {"credentials.admin_api_key_wo", "credentials.api_token_wo"},
	"archestra_mcp_registry_entry":  {"local_config.image_pull_secrets.password_wo", "remote_config.oauth_config.client_secret_wo"},
	"archestra_mcp_server":          {"access_token_wo", "environment_values_wo"},
	"archestra_model_provider":      {"api_key_wo", "aws_access_key_id_wo", "aws_secret_access_key_wo", "aws_session_token_wo", "extra_headers_wo"},
	"archestra_remote_agent":        {"auth_wo"},
	"archestra_webhook_trigger":     {"secret_wo"},
}

// writeOnlyFields walks a schema and returns the dotted paths of attributes
// that are write-only or named `_wo`, with whether each is write-only and
// sensitive.
func writeOnlyFields(s schema.Schema) map[string]bool {
	found := map[string]bool{}
	var walkAttr func(prefix string, name string, a schema.Attribute)
	var walkBlock func(prefix string, b schema.Block)
	walkAttr = func(prefix, name string, a schema.Attribute) {
		full := prefix + name
		if strings.HasSuffix(name, "_wo") || a.IsWriteOnly() {
			found[full] = a.IsWriteOnly() && a.IsSensitive() && !a.IsComputed()
		}
		switch nested := a.(type) {
		case schema.SingleNestedAttribute:
			for child, c := range nested.Attributes {
				walkAttr(full+".", child, c)
			}
		case schema.ListNestedAttribute:
			for child, c := range nested.NestedObject.Attributes {
				walkAttr(full+".", child, c)
			}
		}
	}
	walkBlock = func(prefix string, b schema.Block) {
		if single, ok := b.(schema.SingleNestedBlock); ok {
			for name, a := range single.Attributes {
				walkAttr(prefix, name, a)
			}
			for name, child := range single.Blocks {
				walkBlock(prefix+name+".", child)
			}
		}
	}
	for name, a := range s.Attributes {
		walkAttr("", name, a)
	}
	for name, b := range s.Blocks {
		walkBlock(name+".", b)
	}
	return found
}

// Every `_wo` attribute is write-only and sensitive, every resource has the
// ones listed above and no others, and each has a stored version to send it by.
func TestWriteOnlyAttributesSchema(t *testing.T) {
	ctx := context.Background()
	seen := map[string]bool{}
	for _, ctor := range New("test")().Resources(ctx) {
		r := ctor()
		var meta fwresource.MetadataResponse
		r.Metadata(ctx, fwresource.MetadataRequest{ProviderTypeName: "archestra"}, &meta)
		var resp fwresource.SchemaResponse
		r.Schema(ctx, fwresource.SchemaRequest{}, &resp)
		found := writeOnlyFields(resp.Schema)
		if len(found) == 0 {
			continue
		}
		seen[meta.TypeName] = true
		var names []string
		for name, ok := range found {
			names = append(names, name)
			if !ok {
				t.Errorf("%s.%s must be write-only, sensitive and not computed", meta.TypeName, name)
			}
		}
		sort.Strings(names)
		if want := writeOnlyAttributes[meta.TypeName]; strings.Join(names, ",") != strings.Join(want, ",") {
			t.Errorf("%s write-only attributes = %v, want %v", meta.TypeName, names, want)
		}
		hasVersion := false
		for name, a := range resp.Schema.Attributes {
			if strings.HasSuffix(name, "_wo_version") {
				hasVersion = true
				if a.IsWriteOnly() || a.IsSensitive() || !a.IsOptional() {
					t.Errorf("%s.%s must be a stored, optional, non-sensitive string", meta.TypeName, name)
				}
			}
		}
		if !hasVersion {
			t.Errorf("%s has write-only attributes but no _wo_version attribute", meta.TypeName)
		}
	}
	for name := range writeOnlyAttributes {
		if !seen[name] {
			t.Errorf("%s has no write-only attributes", name)
		}
	}
}

// fakeAPI is a minimal Archestra API: /health plus the handler under test. It
// records the bodies of every write.
type fakeAPI struct {
	mu     sync.Mutex
	handle func(w http.ResponseWriter, req *http.Request, body map[string]any)
	writes []map[string]any
}

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	if req.URL.Path == "/health" {
		fmt.Fprint(w, `{"version":"1.6.0"}`)
		return
	}
	var body map[string]any
	if req.Method == http.MethodPost || req.Method == http.MethodPut || req.Method == http.MethodPatch {
		_ = json.NewDecoder(req.Body).Decode(&body)
		f.writes = append(f.writes, body)
	}
	f.handle(w, req, body)
}

// lastWrite returns the value at a dotted path in the latest write body, and
// whether it was there.
func (f *fakeAPI) lastWrite(dotted string) (any, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.writes) == 0 {
		return nil, false
	}
	var node any = f.writes[len(f.writes)-1]
	for _, key := range strings.Split(dotted, ".") {
		m, ok := node.(map[string]any)
		if !ok {
			return nil, false
		}
		if node, ok = m[key]; !ok {
			return nil, false
		}
	}
	return node, true
}

func (f *fakeAPI) writeCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.writes)
}

func expectSent(api *fakeAPI, want map[string]string, absent ...string) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		for key, value := range want {
			if got, ok := api.lastWrite(key); !ok || got != value {
				return fmt.Errorf("%s = %v, want %q", key, got, value)
			}
		}
		for _, key := range absent {
			if got, ok := api.lastWrite(key); ok {
				return fmt.Errorf("%s = %v, want it left out", key, got)
			}
		}
		return nil
	}
}

func expectWrites(api *fakeAPI, want int) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		if got := api.writeCount(); got != want {
			return fmt.Errorf("%d writes, want %d", got, want)
		}
		return nil
	}
}

func providerBlock(url string) string {
	return fmt.Sprintf("provider \"archestra\" {\n  base_url = %q\n  api_key  = \"fixture-key\"\n}\n", url)
}

// A ChatOps integration (merge-patch with AttrSpec) gets its write-only token on
// create and on a version change, never from state, and again after the backend
// loses it.
func TestChatOpsTelegramWriteOnlyToken(t *testing.T) {
	stored := map[string]any{}
	api := &fakeAPI{}
	api.handle = func(w http.ResponseWriter, req *http.Request, body map[string]any) {
		if req.URL.Path != "/api/chatops/config/telegram" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if req.Method == http.MethodPut {
			for key, value := range body {
				stored[key] = value
			}
		}
		enabled, _ := stored["enabled"].(bool)
		_ = json.NewEncoder(w).Encode(map[string]any{"enabled": enabled, "configured": enabled && stored["botToken"] != nil, "updatedAt": nil})
	}
	server := httptest.NewServer(api)
	defer server.Close()
	const name = "archestra_chatops_telegram.test"
	config := func(token, version string) string {
		return providerBlock(server.URL) + fmt.Sprintf(`resource "archestra_chatops_telegram" "test" {
  bot_token_wo         = %q
  bot_token_wo_version = %q
}`, token, version)
	}
	noSecret := []statecheck.StateCheck{
		statecheck.ExpectKnownValue(name, tfjsonpath.New("bot_token_wo"), knownvalue.Null()),
		statecheck.ExpectKnownValue(name, tfjsonpath.New("bot_token"), knownvalue.Null()),
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:            config("tg-one", "1"),
				ConfigStateChecks: noSecret,
				Check:             expectSent(api, map[string]string{"botToken": "tg-one"}),
			},
			{
				Config:           config("tg-two", "1"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			},
			{
				Config:            config("tg-two", "2"),
				ConfigStateChecks: noSecret,
				Check:             expectSent(api, map[string]string{"botToken": "tg-two"}),
			},
			{
				PreConfig: func() { delete(stored, "botToken") },
				Config:    config("tg-two", "2"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
				}},
				Check: expectSent(api, map[string]string{"botToken": "tg-two"}),
			},
		},
	})
}

// A typed-model resource with an Optional+Computed secret: the write-only token
// creates the registration, a stored token moves to it without staying in
// state, and only a version change sends it again.
func TestGithubPatWriteOnlyToken(t *testing.T) {
	const id = "33333333-3333-4333-8333-333333333333"
	var pat map[string]any
	api := &fakeAPI{}
	api.handle = func(w http.ResponseWriter, req *http.Request, body map[string]any) {
		item := func() map[string]any {
			return map[string]any{"id": id, "name": pat["name"], "organizationId": "org", "createdAt": "2026-01-01T00:00:00Z", "updatedAt": "2026-01-01T00:00:00Z"}
		}
		switch {
		case req.Method == http.MethodPost && req.URL.Path == "/api/github-pats":
			pat = body
			_ = json.NewEncoder(w).Encode(item())
		case req.Method == http.MethodGet && req.URL.Path == "/api/github-pats":
			items := []any{}
			if pat != nil {
				items = append(items, item())
			}
			_ = json.NewEncoder(w).Encode(items)
		case req.Method == http.MethodPut && req.URL.Path == "/api/github-pats/"+id:
			for key, value := range body {
				pat[key] = value
			}
			_ = json.NewEncoder(w).Encode(item())
		case req.Method == http.MethodDelete && req.URL.Path == "/api/github-pats/"+id:
			pat = nil
			fmt.Fprint(w, `{"success":true}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}
	server := httptest.NewServer(api)
	defer server.Close()
	const name = "archestra_github_pat.test"
	stored := func(patName, token string) string {
		return providerBlock(server.URL) + fmt.Sprintf(`resource "archestra_github_pat" "test" {
  name  = %q
  token = %q
}`, patName, token)
	}
	writeOnly := func(patName, token, version string) string {
		return providerBlock(server.URL) + fmt.Sprintf(`resource "archestra_github_pat" "test" {
  name             = %q
  token_wo         = %q
  token_wo_version = %q
}`, patName, token, version)
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:            stored("ci", "ghp-stored"),
				ConfigStateChecks: []statecheck.StateCheck{statecheck.ExpectKnownValue(name, tfjsonpath.New("token"), knownvalue.StringExact("ghp-stored"))},
				Check:             expectSent(api, map[string]string{"token": "ghp-stored"}),
			},
			// Moving to the write-only token drops the stored copy.
			{
				Config: writeOnly("ci", "ghp-one", "1"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(name, tfjsonpath.New("token"), knownvalue.Null()),
					statecheck.ExpectKnownValue(name, tfjsonpath.New("token_wo"), knownvalue.Null()),
				},
				Check: expectSent(api, map[string]string{"token": "ghp-one"}),
			},
			// A rename alone leaves the token out.
			{
				Config: writeOnly("ci-renamed", "ghp-two", "1"),
				Check:  expectSent(api, map[string]string{"name": "ci-renamed"}, "token"),
			},
			{
				Config: writeOnly("ci-renamed", "ghp-two", "2"),
				Check:  expectSent(api, map[string]string{"token": "ghp-two"}),
			},
		},
	})

	// Created with the write-only token from the start.
	pat = nil
	api.writes = nil
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:            writeOnly("ci", "ghp-new", "1"),
			ConfigStateChecks: []statecheck.StateCheck{statecheck.ExpectKnownValue(name, tfjsonpath.New("token"), knownvalue.Null())},
			Check:             resource.ComposeTestCheckFunc(expectSent(api, map[string]string{"token": "ghp-new"}), expectWrites(api, 1)),
		}},
	})
}

// Nested write-only secrets: the whole config they belong to is sent with them,
// a change elsewhere leaves them out, and a secret the backend no longer
// reports is sent again.
func TestIdentityProviderWriteOnlySecrets(t *testing.T) {
	const id = "idp-1"
	var stored map[string]any
	api := &fakeAPI{}
	api.handle = func(w http.ResponseWriter, req *http.Request, body map[string]any) {
		respond := func() {
			oidc, _ := stored["oidcConfig"].(map[string]any)
			redacted := map[string]any{}
			var configured []string
			for key, value := range oidc {
				if key == "clientSecret" {
					configured = append(configured, "oidcConfig.clientSecret")
					continue
				}
				redacted[key] = value
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": id, "providerId": stored["providerId"], "domain": stored["domain"], "issuer": stored["issuer"],
				"ssoLoginEnabled": false, "domainVerified": true, "organizationId": "org", "userId": "user",
				"configuredSecretPaths": configured, "oidcConfig": redacted,
			})
		}
		switch {
		case req.Method == http.MethodPost && req.URL.Path == "/api/identity-providers":
			stored = body
			respond()
		case req.Method == http.MethodGet && req.URL.Path == "/api/identity-providers/"+id:
			respond()
		case req.Method == http.MethodPut && req.URL.Path == "/api/identity-providers/"+id:
			// The API keeps a stored secret the new config leaves out.
			previous, _ := stored["oidcConfig"].(map[string]any)
			for key, value := range body {
				stored[key] = value
			}
			if next, ok := body["oidcConfig"].(map[string]any); ok {
				kept := map[string]any{}
				for key, value := range next {
					kept[key] = value
				}
				if kept["clientSecret"] == nil && previous["clientSecret"] != nil {
					kept["clientSecret"] = previous["clientSecret"]
				}
				stored["oidcConfig"] = kept
			}
			respond()
		case req.Method == http.MethodDelete && req.URL.Path == "/api/identity-providers/"+id:
			stored = nil
			fmt.Fprint(w, `{"success":true}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}
	server := httptest.NewServer(api)
	defer server.Close()
	const name = "archestra_identity_provider.test"
	config := func(clientID, secret, version string) string {
		return providerBlock(server.URL) + fmt.Sprintf(`resource "archestra_identity_provider" "test" {
  provider_id        = "okta"
  domain             = "example.com"
  issuer             = "https://idp.example.com"
  secrets_wo_version = %q
  oidc_config {
    issuer                 = "https://idp.example.com"
    discovery_endpoint     = "https://idp.example.com/.well-known/openid-configuration"
    client_id              = %q
    client_secret_wo       = %q
    authorization_endpoint = "https://idp.example.com/authorize"
    token_endpoint         = "https://idp.example.com/token"
    user_info_endpoint     = "https://idp.example.com/userinfo"
    jwks_endpoint          = "https://idp.example.com/jwks"
    skip_discovery         = false
    token_endpoint_authentication = "client_secret_post"
  }
}`, version, clientID, secret)
	}
	noSecret := []statecheck.StateCheck{
		statecheck.ExpectKnownValue(name, tfjsonpath.New("oidc_config").AtMapKey("client_secret"), knownvalue.Null()),
		statecheck.ExpectKnownValue(name, tfjsonpath.New("oidc_config").AtMapKey("client_secret_wo"), knownvalue.Null()),
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:            config("client-a", "secret-one", "1"),
				ConfigStateChecks: noSecret,
				Check:             expectSent(api, map[string]string{"oidcConfig.clientSecret": "secret-one", "oidcConfig.clientId": "client-a"}),
			},
			// Another config change resends the config without the secret.
			{
				Config: config("client-b", "secret-two", "1"),
				Check:  expectSent(api, map[string]string{"oidcConfig.clientId": "client-b"}, "oidcConfig.clientSecret"),
			},
			// A version change sends the whole config with the secret.
			{
				Config:            config("client-b", "secret-two", "2"),
				ConfigStateChecks: noSecret,
				Check:             expectSent(api, map[string]string{"oidcConfig.clientSecret": "secret-two", "oidcConfig.clientId": "client-b"}),
			},
			{
				PreConfig: func() {
					api.mu.Lock()
					if oidc, ok := stored["oidcConfig"].(map[string]any); ok {
						delete(oidc, "clientSecret")
					}
					api.mu.Unlock()
				},
				Config: config("client-b", "secret-two", "2"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
				}},
				Check: expectSent(api, map[string]string{"oidcConfig.clientSecret": "secret-two"}),
			},
		},
	})
}

// Configurations that use none of the write-only attributes stay valid, on
// every resource that has them.
func TestWriteOnlyVersionOptional(t *testing.T) {
	api := &fakeAPI{handle: func(w http.ResponseWriter, _ *http.Request, _ map[string]any) { w.WriteHeader(http.StatusNotFound) }}
	server := httptest.NewServer(api)
	defer server.Close()
	configs := map[string]string{
		"credential": `resource "archestra_credential" "test" {
  key                = "openrouter"
  name               = "OpenRouter API key"
  allow_personal     = false
  allow_organization = true
  organization_value = "stored"
}`,
		"slack agent bot": `resource "archestra_chatops_slack_agent_bot" "test" {
  agent_id  = "22222222-2222-4222-8222-222222222222"
  bot_token = "xoxb-stored"
}`,
		"telegram": `resource "archestra_chatops_telegram" "test" {
  bot_token = "tg-stored"
}`,
		"knowledge connector": `resource "archestra_knowledge_connector" "test" {
  name           = "docs"
  connector_type = "web_crawler"
  config         = jsonencode({ startUrl = "https://docs.example.com" })
  credentials = {
    email     = "reader"
    api_token = "stored"
  }
}`,
		"slack": `resource "archestra_chatops_slack" "test" {
  connection_mode = "socket"
  app_id          = "A0123456789"
  bot_token       = "xoxb-stored"
  app_level_token = "xapp-stored"
}`,
		"ms teams": `resource "archestra_chatops_ms_teams" "test" {
  app_id     = "00000000-0000-0000-0000-000000000000"
  tenant_id  = "11111111-1111-1111-1111-111111111111"
  app_secret = "stored"
}`,
		"blob provider": `resource "archestra_blob_provider" "test" {
  name = "bucket"
  gcs = {
    bucket      = "acme"
    auth_method = "service_account_key"
  }
  credentials = { serviceAccountKey = "stored" }
}`,
		"github app": `resource "archestra_github_app" "test" {
  name            = "app"
  app_id          = "12345"
  installation_id = "67890"
  private_key     = "stored"
}`,
		"github pat": `resource "archestra_github_pat" "test" {
  name  = "pat"
  token = "stored"
}`,
		"identity provider": `resource "archestra_identity_provider" "test" {
  provider_id = "okta"
  domain      = "example.com"
  issuer      = "https://idp.example.com"
  oidc_config {
    issuer             = "https://idp.example.com"
    discovery_endpoint = "https://idp.example.com/.well-known/openid-configuration"
    client_id          = "archestra"
    client_secret      = "stored"
  }
}`,
		"registry entry": `resource "archestra_mcp_registry_entry" "test" {
  name = "remote"
  remote_config = {
    url = "https://mcp.example.com/mcp"
    oauth_config = {
      client_id     = "client"
      client_secret = "stored"
      redirect_uris = ["https://app.example.com/cb"]
    }
  }
}`,
		"mcp server": `resource "archestra_mcp_server" "test" {
  name         = "github"
  catalog_id   = "33333333-3333-4333-8333-333333333333"
  access_token = "stored"
}`,
		"model provider": `resource "archestra_model_provider" "test" {
  name          = "openai"
  llm_provider  = "openai"
  api_key       = "stored"
  extra_headers = { "X-Team" = "eng" }
}`,
		"webhook trigger": `resource "archestra_webhook_trigger" "test" {
  name             = "github"
  agent_id         = "33333333-3333-4333-8333-333333333333"
  signature_scheme = "hmac_sha256"
  hmac             = { signature_header = "x-signature" }
  instructions     = "Triage."
}`,
		"remote agent": `resource "archestra_remote_agent" "test" {
  name    = "external"
  enabled = false
  source = jsonencode({
    type = "inline_card"
    agentCard = {
      name                 = "External agent"
      description          = "External A2A service."
      version              = "1.0.0"
      supportedInterfaces  = [{ url = "https://a2a.example.invalid/agent", protocolBinding = "JSONRPC", protocolVersion = "1.0" }]
      capabilities         = { streaming = false }
      defaultInputModes    = ["text/plain"]
      defaultOutputModes   = ["text/plain"]
      skills               = []
      securitySchemes      = {}
      securityRequirements = []
    }
  })
  auth = jsonencode({ type = "bearer", credential = "stored" })
}`,
	}
	for typeName := range writeOnlyAttributes {
		covered := false
		for _, body := range configs {
			covered = covered || strings.Contains(body, `resource "`+typeName+`"`)
		}
		if !covered {
			t.Errorf("no configuration without write-only attributes for %s", typeName)
		}
	}
	for name, body := range configs {
		t.Run(name, func(t *testing.T) {
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:             providerBlock(server.URL) + body,
					PlanOnly:           true,
					ExpectNonEmptyPlan: true,
				}},
			})
		})
	}
}

// A registry entry sends its whole localConfig or oauthConfig with the
// write-only secrets in place, even when nothing else in it changed.
func TestCatalogItemWriteOnlySecrets(t *testing.T) {
	ctx := t.Context()
	r := &MCPServerRegistryResource{}
	var s fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &s)
	typ := schemaObjectType(t, r)
	localType := mustAs[tftypes.Object](typ.AttributeTypes["local_config"])
	pullType := mustAs[tftypes.List](localType.AttributeTypes["image_pull_secrets"])
	entryType := mustAs[tftypes.Object](pullType.ElementType)
	pulls := tftypes.NewValue(pullType, []tftypes.Value{
		nullFilled(entryType, map[string]tftypes.Value{"source": str("credentials"), "server": str("ghcr.io"), "username": str("bot"), "password_wo": str("pw-1")}),
		nullFilled(entryType, map[string]tftypes.Value{"source": str("existing"), "name": str("regcred")}),
	})
	local := nullFilled(typ, map[string]tftypes.Value{
		"name":         str("local"),
		"local_config": nullFilled(localType, map[string]tftypes.Value{"command": str("node"), "image_pull_secrets": pulls}),
	})
	var diags diag.Diagnostics
	patch := map[string]any{}
	sent := addCatalogItemWriteOnly(ctx, patch, local, "local", tfsdk.Config{Schema: s.Schema, Raw: local}, &diags)
	want := map[string]any{"localConfig": map[string]any{"command": "node", "imagePullSecrets": []any{
		map[string]any{"source": "credentials", "server": "ghcr.io", "username": "bot", "password": "pw-1"},
		map[string]any{"source": "existing", "name": "regcred"},
	}}}
	if got := jsonRoundTrip(t, patch); !reflect.DeepEqual(got, jsonRoundTrip(t, want)) || diags.HasError() || !reflect.DeepEqual(sent, []string{"password_wo"}) {
		t.Fatalf("patch = %v, sent = %v (%v)", got, sent, diags)
	}

	remoteType := mustAs[tftypes.Object](typ.AttributeTypes["remote_config"])
	oauthType := mustAs[tftypes.Object](remoteType.AttributeTypes["oauth_config"])
	remote := nullFilled(typ, map[string]tftypes.Value{
		"name": str("remote"),
		"remote_config": nullFilled(remoteType, map[string]tftypes.Value{
			"url": str("https://mcp.example.com/mcp"),
			"oauth_config": nullFilled(oauthType, map[string]tftypes.Value{
				"client_id":        str("client"),
				"client_secret_wo": str("cs-1"),
				"redirect_uris":    tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{str("https://app.example.com/cb")}),
			}),
		}),
	})
	patch = map[string]any{}
	sent = addCatalogItemWriteOnly(ctx, patch, remote, "remote", tfsdk.Config{Schema: s.Schema, Raw: remote}, &diags)
	oauth, _ := patch["oauthConfig"].(map[string]any)
	if oauth["client_secret"] != "cs-1" || oauth["client_id"] != "client" || oauth["server_url"] != "https://mcp.example.com/mcp" || diags.HasError() || !reflect.DeepEqual(sent, []string{"client_secret_wo"}) {
		t.Fatalf("oauthConfig = %v, sent = %v (%v)", oauth, sent, diags)
	}
}

// A model provider keeps write-only headers out of state although the API
// returns them, and sends the write-only key again once the API lost it.
func TestModelProviderWriteOnlySecrets(t *testing.T) {
	const id = "44444444-4444-4444-8444-444444444444"
	var key map[string]any
	api := &fakeAPI{}
	api.handle = func(w http.ResponseWriter, req *http.Request, body map[string]any) {
		item := func() map[string]any {
			out := map[string]any{
				"id": id, "name": key["name"], "provider": "openai", "scope": "org", "isPrimary": false, "isSystem": false,
				"organizationId": "org", "createdAt": "2026-01-01T00:00:00Z", "updatedAt": "2026-01-01T00:00:00Z",
				"extraHeaders": key["extraHeaders"], "secretId": nil, "baseUrl": nil, "teamId": nil, "userId": nil,
			}
			if key["apiKey"] != nil {
				out["secretId"] = "55555555-5555-4555-8555-555555555555"
			}
			return out
		}
		switch {
		case req.Method == http.MethodPost && req.URL.Path == "/api/llm-provider-api-keys":
			key = body
			_ = json.NewEncoder(w).Encode(item())
		case req.URL.Path == "/api/llm-provider-api-keys/"+id && req.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(item())
		case req.URL.Path == "/api/llm-provider-api-keys/"+id && req.Method == http.MethodPatch:
			for k, v := range body {
				key[k] = v
			}
			_ = json.NewEncoder(w).Encode(item())
		case req.URL.Path == "/api/llm-provider-api-keys/"+id && req.Method == http.MethodDelete:
			key = nil
			fmt.Fprint(w, `{"success":true}`)
		default:
			// Permission policies: a key managed without `permissions`.
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{"error":{"message":"forbidden","type":"api_authorization_error"}}`)
		}
	}
	server := httptest.NewServer(api)
	defer server.Close()
	const name = "archestra_model_provider.test"
	config := providerBlock(server.URL) + `resource "archestra_model_provider" "test" {
  name               = "openai"
  llm_provider       = "openai"
  api_key_wo         = "sk-one"
  extra_headers_wo   = { "X-Token" = "header-one" }
  secrets_wo_version = "1"
}`
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(name, tfjsonpath.New("api_key"), knownvalue.Null()),
					statecheck.ExpectKnownValue(name, tfjsonpath.New("extra_headers"), knownvalue.Null()),
				},
				Check: expectSent(api, map[string]string{"apiKey": "sk-one", "extraHeaders.X-Token": "header-one"}),
			},
			{
				Config:           config,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			},
			{
				PreConfig: func() { delete(key, "apiKey") },
				Config:    config,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
				}},
				Check: expectSent(api, map[string]string{"apiKey": "sk-one", "extraHeaders.X-Token": "header-one"}),
			},
		},
	})
}

// Write-only values of a custom string type, such as the remote agent's
// normalized JSON `auth_wo`, read from config like plain strings.
func TestConfigStringReadsCustomStringTypes(t *testing.T) {
	ctx := t.Context()
	r := &RemoteAgentResource{}
	var s fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &s)
	typ := schemaObjectType(t, r)
	for name, tc := range map[string]struct {
		set  map[string]tftypes.Value
		want string
		ok   bool
	}{
		"set":   {map[string]tftypes.Value{"auth_wo": str(`{"type":"none"}`)}, `{"type":"none"}`, true},
		"unset": {map[string]tftypes.Value{}, "", false},
	} {
		t.Run(name, func(t *testing.T) {
			var diags diag.Diagnostics
			config := tfsdk.Config{Schema: s.Schema, Raw: nullFilled(typ, tc.set)}
			got, ok := configString(ctx, config, path.Root("auth_wo"), &diags)
			if got != tc.want || ok != tc.ok || diags.HasError() {
				t.Fatalf("configString = %q, %v (%v)", got, ok, diags)
			}
		})
	}
}
