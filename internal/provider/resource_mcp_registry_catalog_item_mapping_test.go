package provider

import (
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// parseCatalogResp wraps a JSON body in a fake 200 response and runs it
// through the same generated parser the real Read path uses, so tests
// exercise wire-format parsing identically to production.
func parseCatalogResp(t *testing.T, body string) *client.GetInternalMcpCatalogItemResponse {
	t.Helper()
	rsp := &http.Response{
		StatusCode: 200,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
	parsed, err := client.ParseGetInternalMcpCatalogItemResponse(rsp)
	if err != nil {
		t.Fatalf("ParseGetInternalMcpCatalogItemResponse: %v", err)
	}
	if parsed.JSON200 == nil {
		t.Fatal("JSON200 nil; check Content-Type and status in test fixture")
	}
	return parsed
}

// Typed-assertion helpers. attr.Value is the framework's interface type;
// production code uses comma-ok everywhere via the framework's typed APIs,
// but in test extraction we routinely walk attribute maps. These helpers
// keep the lint clean (no forcetypeassert) and surface mismatches as a
// test failure instead of a panic.
func asString(t *testing.T, v attr.Value) types.String {
	t.Helper()
	s, ok := v.(types.String)
	if !ok {
		t.Fatalf("expected types.String, got %T", v)
	}
	return s
}

func asBool(t *testing.T, v attr.Value) types.Bool {
	t.Helper()
	b, ok := v.(types.Bool)
	if !ok {
		t.Fatalf("expected types.Bool, got %T", v)
	}
	return b
}

func asInt64(t *testing.T, v attr.Value) types.Int64 {
	t.Helper()
	i, ok := v.(types.Int64)
	if !ok {
		t.Fatalf("expected types.Int64, got %T", v)
	}
	return i
}

func asList(t *testing.T, v attr.Value) types.List {
	t.Helper()
	l, ok := v.(types.List)
	if !ok {
		t.Fatalf("expected types.List, got %T", v)
	}
	return l
}

func asSet(t *testing.T, v attr.Value) types.Set {
	t.Helper()
	s, ok := v.(types.Set)
	if !ok {
		t.Fatalf("expected types.Set, got %T", v)
	}
	return s
}

func asObject(t *testing.T, v attr.Value) types.Object {
	t.Helper()
	o, ok := v.(types.Object)
	if !ok {
		t.Fatalf("expected types.Object, got %T", v)
	}
	return o
}

func TestMapCatalogEnterpriseManagedConfig(t *testing.T) {
	t.Parallel()

	t.Run("nil returns nil", func(t *testing.T) {
		got := mapCatalogEnterpriseManagedConfig(parseCatalogResp(t, `{}`))
		if got != nil {
			t.Errorf("got %+v, want nil", got)
		}
	})

	t.Run("populated maps each kind of field", func(t *testing.T) {
		body := `{
			"enterpriseManagedConfig": {
				"identityProviderId": "11111111-1111-1111-1111-111111111111",
				"resourceType": "api",
				"resourceIdentifier": "https://api.example.com",
				"scopes": ["read", "write"],
				"cacheTtlSeconds": 3600,
				"fallbackMode": "fail",
				"audience": "aud-x"
			}
		}`
		got := mapCatalogEnterpriseManagedConfig(parseCatalogResp(t, body))
		if got == nil {
			t.Fatal("got nil, want populated")
			return
		}
		// stringValueOrNull on *string
		if got.IdentityProviderId.ValueString() != "11111111-1111-1111-1111-111111111111" {
			t.Errorf("IdentityProviderId = %q", got.IdentityProviderId.ValueString())
		}
		if got.Audience.ValueString() != "aud-x" {
			t.Errorf("Audience = %q", got.Audience.ValueString())
		}
		// inline if/else on *enum (typed string alias)
		if got.ResourceType.ValueString() != "api" {
			t.Errorf("ResourceType = %q", got.ResourceType.ValueString())
		}
		if got.FallbackMode.ValueString() != "fail" {
			t.Errorf("FallbackMode = %q", got.FallbackMode.ValueString())
		}
		// inline if/else on *int
		if got.CacheTtlSeconds.ValueInt64() != 3600 {
			t.Errorf("CacheTtlSeconds = %d", got.CacheTtlSeconds.ValueInt64())
		}
		// *[]string via ListValueFrom
		if got.Scopes.IsNull() || len(got.Scopes.Elements()) != 2 {
			t.Errorf("Scopes = %v, want list of 2", got.Scopes)
		}
		// fields not in the JSON should be null, not empty string
		if !got.HeaderName.IsNull() {
			t.Errorf("HeaderName = %v, want null", got.HeaderName)
		}
	})
}

func TestFlattenCatalogAwsIamConfigAndToolPrefix(t *testing.T) {
	t.Parallel()

	t.Run("absent is null", func(t *testing.T) {
		var data MCPServerRegistryResourceModel
		var diags diag.Diagnostics
		flattenCurrentCatalogFields(&data, parseCatalogResp(t, `{}`), &diags)
		if diags.HasError() || data.AwsIamConfig != nil || !data.ToolPrefix.IsNull() {
			t.Errorf("got aws_iam_config=%+v tool_prefix=%v diags=%v, want both null", data.AwsIamConfig, data.ToolPrefix, diags)
		}
	})

	t.Run("populated maps each field, audience optional", func(t *testing.T) {
		var data MCPServerRegistryResourceModel
		var diags diag.Diagnostics
		flattenCurrentCatalogFields(&data, parseCatalogResp(t, `{
			"toolPrefix": "agentcore",
			"awsIamConfig": {"roleArn": "arn:aws:iam::123456789012:role/agents", "region": "us-east-1", "service": "bedrock-agentcore"}
		}`), &diags)
		if diags.HasError() {
			t.Fatal(diags)
		}
		if data.ToolPrefix.ValueString() != "agentcore" {
			t.Errorf("ToolPrefix = %v", data.ToolPrefix)
		}
		got := data.AwsIamConfig
		if got == nil || got.RoleArn.ValueString() != "arn:aws:iam::123456789012:role/agents" ||
			got.Region.ValueString() != "us-east-1" || got.Service.ValueString() != "bedrock-agentcore" || !got.Audience.IsNull() {
			t.Errorf("AwsIamConfig = %+v", got)
		}
	})
}

func TestFlattenCatalogWorkloadGrantConfig(t *testing.T) {
	t.Parallel()

	t.Run("absent is null", func(t *testing.T) {
		var data MCPServerRegistryResourceModel
		var diags diag.Diagnostics
		flattenCurrentCatalogFields(&data, parseCatalogResp(t, `{"workloadGrantConfig": null}`), &diags)
		if diags.HasError() || data.WorkloadGrantConfig != nil {
			t.Errorf("got workload_grant_config=%+v diags=%v, want null", data.WorkloadGrantConfig, diags)
		}
	})

	t.Run("empty object keeps every setting null", func(t *testing.T) {
		var data MCPServerRegistryResourceModel
		var diags diag.Diagnostics
		flattenCurrentCatalogFields(&data, parseCatalogResp(t, `{"workloadGrantConfig": {}}`), &diags)
		got := data.WorkloadGrantConfig
		if diags.HasError() || got == nil || !got.Scopes.IsNull() || !got.AccessTokenScopes.IsNull() ||
			!got.AuthorizationServer.IsNull() || !got.Audience.IsNull() || got.WorkloadIdentityProvider != nil {
			t.Errorf("WorkloadGrantConfig = %+v diags=%v", got, diags)
		}
	})

	t.Run("populated maps each field", func(t *testing.T) {
		var data MCPServerRegistryResourceModel
		var diags diag.Diagnostics
		flattenCurrentCatalogFields(&data, parseCatalogResp(t, `{"workloadGrantConfig": {
			"scopes": ["tickets:read", "tickets:write"],
			"accessTokenScopes": ["tickets:read"],
			"authorizationServer": "https://auth.example.com",
			"audience": "https://auth.example.com/token",
			"workloadIdentityProvider": {"tokenEndpoint": "https://idp.example.com/token"}
		}}`), &diags)
		if diags.HasError() {
			t.Fatal(diags)
		}
		got := data.WorkloadGrantConfig
		if got == nil || len(got.Scopes.Elements()) != 2 || len(got.AccessTokenScopes.Elements()) != 1 ||
			got.AuthorizationServer.ValueString() != "https://auth.example.com" ||
			got.Audience.ValueString() != "https://auth.example.com/token" ||
			got.WorkloadIdentityProvider == nil ||
			got.WorkloadIdentityProvider.TokenEndpoint.ValueString() != "https://idp.example.com/token" ||
			!got.WorkloadIdentityProvider.SubjectTokenAudience.IsNull() {
			t.Errorf("WorkloadGrantConfig = %+v", got)
		}
	})
}

func TestMapCatalogLabels(t *testing.T) {
	t.Parallel()

	t.Run("empty list", func(t *testing.T) {
		got := mapCatalogLabels(parseCatalogResp(t, `{}`))
		if !got.IsNull() {
			t.Errorf("expected null, got %v", got)
		}
	})

	t.Run("two labels", func(t *testing.T) {
		body := `{"labels":[{"key":"env","value":"prod"},{"key":"team","value":"infra"}]}`
		got := mapCatalogLabels(parseCatalogResp(t, body))
		if got.IsNull() || len(got.Elements()) != 2 {
			t.Fatalf("expected 2 elements, got %v", got)
		}
	})
}

func TestMapCatalogAuthFields(t *testing.T) {
	t.Parallel()

	t.Run("nil pointer", func(t *testing.T) {
		got := mapCatalogAuthFields(parseCatalogResp(t, `{}`))
		if !got.IsNull() {
			t.Errorf("expected null, got %v", got)
		}
	})

	t.Run("description optional", func(t *testing.T) {
		body := `{"authFields":[
			{"name":"token","label":"Token","type":"string","required":true,"description":"API token"},
			{"name":"region","label":"Region","type":"string","required":false}
		]}`
		got := mapCatalogAuthFields(parseCatalogResp(t, body))
		if got.IsNull() || len(got.Elements()) != 2 {
			t.Fatalf("expected 2 elements, got %v", got)
		}
		first := asObject(t, got.Elements()[0]).Attributes()
		if asString(t, first["description"]).ValueString() != "API token" {
			t.Errorf("first description = %v", first["description"])
		}
		second := asObject(t, got.Elements()[1]).Attributes()
		if !asString(t, second["description"]).IsNull() {
			t.Errorf("second description = %v, want null", second["description"])
		}
	})
}

func TestMapCatalogLocalConfig(t *testing.T) {
	t.Parallel()

	priorNull := types.ObjectNull(localConfigAttrTypes)

	t.Run("nil returns ObjectNull", func(t *testing.T) {
		got := mapCatalogLocalConfig(t.Context(), parseCatalogResp(t, `{}`), priorNull)
		if !got.IsNull() {
			t.Errorf("expected null, got %v", got)
		}
	})

	t.Run("minimal: just command, optionals null", func(t *testing.T) {
		body := `{"localConfig":{"command":"npx"}}`
		got := mapCatalogLocalConfig(t.Context(), parseCatalogResp(t, body), priorNull)
		if got.IsNull() {
			t.Fatal("got null, want populated")
		}
		attrs := got.Attributes()
		if asString(t, attrs["command"]).ValueString() != "npx" {
			t.Errorf("command = %v", attrs["command"])
		}
		if !asList(t, attrs["arguments"]).IsNull() {
			t.Errorf("arguments = %v, want null", attrs["arguments"])
		}
		if !asSet(t, attrs["environment"]).IsNull() {
			t.Errorf("environment = %v, want null", attrs["environment"])
		}
	})

	t.Run("environment with default scalar collapse", func(t *testing.T) {
		// envVar.Default is *any in the wire — strings collapse via JSON unquote,
		// non-strings keep their JSON encoding. This test pins both branches.
		body := `{"localConfig":{"environment":[
			{"key":"FOO","type":"value","default":"hello","promptOnInstallation":false},
			{"key":"PORT","type":"value","default":8080,"promptOnInstallation":false}
		]}}`
		got := mapCatalogLocalConfig(t.Context(), parseCatalogResp(t, body), priorNull)
		envSet := asSet(t, got.Attributes()["environment"])
		elements := envSet.Elements()
		if len(elements) != 2 {
			t.Fatalf("env elements = %d, want 2", len(elements))
		}
		// Set ordering isn't deterministic — collect into a key→default map.
		defaults := map[string]string{}
		for _, e := range elements {
			fields := asObject(t, e).Attributes()
			defaults[asString(t, fields["key"]).ValueString()] = asString(t, fields["default"]).ValueString()
		}
		if defaults["FOO"] != "hello" {
			t.Errorf("FOO default = %q, want unquoted 'hello'", defaults["FOO"])
		}
		if defaults["PORT"] != "8080" {
			t.Errorf("PORT default = %q, want JSON-encoded '8080'", defaults["PORT"])
		}
	})
}

func TestMapCatalogImagePullSecrets(t *testing.T) {
	t.Parallel()

	t.Run("no IPS in body", func(t *testing.T) {
		got := mapCatalogImagePullSecrets(t.Context(), []byte(`{"localConfig":{}}`), types.ObjectNull(localConfigAttrTypes))
		if !got.IsNull() {
			t.Errorf("expected null, got %v", got)
		}
	})

	t.Run("malformed body returns null (not panic)", func(t *testing.T) {
		got := mapCatalogImagePullSecrets(t.Context(), []byte(`not json at all`), types.ObjectNull(localConfigAttrTypes))
		if !got.IsNull() {
			t.Errorf("expected null, got %v", got)
		}
	})

	t.Run("populated, no prior state — passwords are null", func(t *testing.T) {
		body := []byte(`{"localConfig":{"imagePullSecrets":[
			{"source":"inline","server":"registry.example.com","username":"u1","email":"u1@example.com"}
		]}}`)
		got := mapCatalogImagePullSecrets(t.Context(), body, types.ObjectNull(localConfigAttrTypes))
		if got.IsNull() || len(got.Elements()) != 1 {
			t.Fatalf("expected 1 element, got %v", got)
		}
		fields := asObject(t, got.Elements()[0]).Attributes()
		if !asString(t, fields["password"]).IsNull() {
			t.Errorf("password = %v, want null (backend doesn't echo)", fields["password"])
		}
		if asString(t, fields["server"]).ValueString() != "registry.example.com" {
			t.Errorf("server = %v", fields["server"])
		}
	})

	t.Run("populated WITH prior state — password preserved", func(t *testing.T) {
		body := []byte(`{"localConfig":{"imagePullSecrets":[
			{"source":"inline","server":"registry.example.com","username":"u1"}
		]}}`)
		prior := mustPriorLocalConfigWithIPS(t, "registry.example.com", "u1", "preserved-secret")
		got := mapCatalogImagePullSecrets(t.Context(), body, prior)
		if got.IsNull() || len(got.Elements()) != 1 {
			t.Fatalf("expected 1 element, got %v", got)
		}
		fields := asObject(t, got.Elements()[0]).Attributes()
		if asString(t, fields["password"]).ValueString() != "preserved-secret" {
			t.Errorf("password = %v, want 'preserved-secret' from prior state", fields["password"])
		}
	})

	t.Run("prior state with mismatched server — password not transferred", func(t *testing.T) {
		body := []byte(`{"localConfig":{"imagePullSecrets":[
			{"source":"inline","server":"registry.example.com","username":"u1"}
		]}}`)
		prior := mustPriorLocalConfigWithIPS(t, "different.registry.com", "u1", "secret-for-other-registry")
		got := mapCatalogImagePullSecrets(t.Context(), body, prior)
		fields := asObject(t, got.Elements()[0]).Attributes()
		if !asString(t, fields["password"]).IsNull() {
			t.Errorf("password = %v, want null (key mismatch)", fields["password"])
		}
	})
}

func TestMapCatalogRemoteConfig(t *testing.T) {
	t.Parallel()

	t.Run("not remote returns null", func(t *testing.T) {
		body := `{"serverType":"local","serverUrl":"https://x.example.com"}`
		got := mapCatalogRemoteConfig(t.Context(), parseCatalogResp(t, body), types.ObjectNull(remoteConfigAttrTypes))
		if !got.IsNull() {
			t.Errorf("expected null, got %v", got)
		}
	})

	t.Run("remote without serverUrl returns null", func(t *testing.T) {
		got := mapCatalogRemoteConfig(t.Context(), parseCatalogResp(t, `{"serverType":"remote"}`), types.ObjectNull(remoteConfigAttrTypes))
		if !got.IsNull() {
			t.Errorf("expected null, got %v", got)
		}
	})

	t.Run("remote without oauth — oauth_config null", func(t *testing.T) {
		body := `{"serverType":"remote","serverUrl":"https://x.example.com"}`
		got := mapCatalogRemoteConfig(t.Context(), parseCatalogResp(t, body), types.ObjectNull(remoteConfigAttrTypes))
		if got.IsNull() {
			t.Fatal("got null, want populated")
		}
		attrs := got.Attributes()
		if asString(t, attrs["url"]).ValueString() != "https://x.example.com" {
			t.Errorf("url = %v", attrs["url"])
		}
		if !asObject(t, attrs["oauth_config"]).IsNull() {
			t.Errorf("oauth_config should be null when omitted")
		}
	})
}

func TestMapCatalogOauthConfig(t *testing.T) {
	t.Parallel()

	t.Run("nil returns ObjectNull", func(t *testing.T) {
		got := mapCatalogOauthConfig(parseCatalogResp(t, `{}`), types.StringNull())
		if !got.IsNull() {
			t.Errorf("expected null, got %v", got)
		}
	})

	t.Run("populated with optional fields and lists", func(t *testing.T) {
		// OauthConfig sub-struct uses snake_case JSON tags (unlike the
		// camelCase top-level catalog item — quirk of the generated parser).
		body := `{"oauthConfig":{
			"client_id":"cid",
			"client_secret":"sec",
			"supports_resource_metadata":true,
			"redirect_uris":["https://a/cb","https://b/cb"],
			"scopes":["read","write"],
			"default_scopes":["read"],
			"streamable_http_port":8443,
			"generic_oauth":true,
			"requires_client_credentials":true
		}}`
		got := mapCatalogOauthConfig(parseCatalogResp(t, body), types.StringNull())
		if got.IsNull() {
			t.Fatal("got null, want populated")
		}
		attrs := got.Attributes()
		if asString(t, attrs["client_id"]).ValueString() != "cid" {
			t.Errorf("client_id = %v", attrs["client_id"])
		}
		if asString(t, attrs["client_secret"]).ValueString() != "sec" {
			t.Errorf("client_secret = %v", attrs["client_secret"])
		}
		if !asBool(t, attrs["supports_resource_metadata"]).ValueBool() {
			t.Error("supports_resource_metadata should be true")
		}
		if l := asList(t, attrs["redirect_uris"]); l.IsNull() || len(l.Elements()) != 2 {
			t.Errorf("redirect_uris = %v", l)
		}
		if asInt64(t, attrs["streamable_http_port"]).ValueInt64() != 8443 {
			t.Errorf("streamable_http_port = %v", attrs["streamable_http_port"])
		}
		if !asBool(t, attrs["generic_oauth"]).ValueBool() {
			t.Error("generic_oauth should be true")
		}
		if !asBool(t, attrs["requires_client_credentials"]).ValueBool() {
			t.Error("requires_client_credentials should be true")
		}
		// Fields absent from JSON should be null, not zero.
		if !asBool(t, attrs["browser_auth"]).IsNull() {
			t.Errorf("browser_auth = %v, want null", attrs["browser_auth"])
		}
		if !asString(t, attrs["grant_type"]).IsNull() {
			t.Errorf("grant_type = %v, want null", attrs["grant_type"])
		}
	})
}

func TestEncodeOAuthConfigSendsRequiresClientCredentials(t *testing.T) {
	t.Parallel()
	objType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"client_id":                   tftypes.String,
		"requires_client_credentials": tftypes.Bool,
	}}
	for name, tc := range map[string]struct {
		value tftypes.Value
		want  any
	}{
		"set":   {tftypes.NewValue(tftypes.Bool, true), true},
		"unset": {tftypes.NewValue(tftypes.Bool, nil), nil},
	} {
		t.Run(name, func(t *testing.T) {
			oc := tftypes.NewValue(objType, map[string]tftypes.Value{
				"client_id":                   tftypes.NewValue(tftypes.String, "cid"),
				"requires_client_credentials": tc.value,
			})
			out, err := encodeOAuthConfig(oc, tftypes.NewValue(tftypes.String, "https://a/mcp"), "srv")
			if err != nil {
				t.Fatal(err)
			}
			if got := out["requires_client_credentials"]; got != tc.want {
				t.Fatalf("requires_client_credentials = %v, want %v", got, tc.want)
			}
		})
	}
}

// End-to-end through mapGetResponseToState — proves the helpers compose correctly.
func TestMapGetResponseToState_LocalServer(t *testing.T) {
	t.Parallel()

	body := `{
		"name": "filesystem",
		"description": "FS access",
		"requiresAuth": false,
		"scope": "public",
		"serverType": "local",
		"localConfig": {
			"command": "npx",
			"arguments": ["-y","@modelcontextprotocol/server-filesystem"]
		},
		"teams": [{"id":"team-1","name":"x"}]
	}`
	apiResp := parseCatalogResp(t, body)

	var data MCPServerRegistryResourceModel
	data.LocalConfig = types.ObjectNull(localConfigAttrTypes)
	var diags diag.Diagnostics

	r := &MCPServerRegistryResource{}
	r.mapGetResponseToState(t.Context(), &data, apiResp, &diags)

	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if data.Name.ValueString() != "filesystem" {
		t.Errorf("Name = %v", data.Name)
	}
	if data.Description.ValueString() != "FS access" {
		t.Errorf("Description = %v", data.Description)
	}
	if data.LocalConfig.IsNull() {
		t.Fatal("LocalConfig should be populated")
	}
	lcCmd := asString(t, data.LocalConfig.Attributes()["command"])
	if lcCmd.ValueString() != "npx" {
		t.Errorf("LocalConfig.command = %v", lcCmd)
	}
	if data.RemoteConfig.IsNull() != true {
		t.Errorf("RemoteConfig should be null for local servers")
	}
}

// mustPriorLocalConfigWithIPS builds a types.Object shaped like LocalConfig
// where image_pull_secrets contains a single entry. Used to exercise the
// password-preservation path in mapCatalogImagePullSecrets.
func mustPriorLocalConfigWithIPS(t *testing.T, server, username, password string) types.Object {
	t.Helper()
	ipsObjType := types.ObjectType{AttrTypes: ipSecretAttrTypes}

	ipsElem, _ := types.ObjectValue(ipSecretAttrTypes, map[string]attr.Value{
		"source":      types.StringValue("inline"),
		"name":        types.StringNull(),
		"server":      types.StringValue(server),
		"username":    types.StringValue(username),
		"password":    types.StringValue(password),
		"password_wo": types.StringNull(),
		"email":       types.StringNull(),
	})
	ipsList, d := types.ListValue(ipsObjType, []attr.Value{ipsElem})
	if d.HasError() {
		t.Fatalf("ListValue: %v", d)
	}

	fields := map[string]attr.Value{
		"command":            types.StringNull(),
		"arguments":          types.ListNull(types.StringType),
		"environment":        types.SetNull(types.ObjectType{AttrTypes: envVariableAttrTypes}),
		"env_from":           types.ListNull(types.ObjectType{AttrTypes: envFromAttrTypes}),
		"docker_image":       types.StringNull(),
		"transport_type":     types.StringNull(),
		"http_port":          types.Int64Null(),
		"http_path":          types.StringNull(),
		"service_account":    types.StringNull(),
		"node_port":          types.Int64Null(),
		"runtime_tier":       types.StringNull(),
		"image_pull_secrets": ipsList,
	}
	obj, d := types.ObjectValue(localConfigAttrTypes, fields)
	if d.HasError() {
		t.Fatalf("ObjectValue: %v", d)
	}
	return obj
}

// A release that keeps stored secrets on the server leaves them out of the
// response; the configured values stay in state, with no drift.
func TestMapCatalogKeepsSecretsTheAPIOmits(t *testing.T) {
	t.Parallel()

	t.Run("environment secret", func(t *testing.T) {
		echoed := `{"localConfig":{"environment":[
			{"key":"TOKEN","type":"secret","value":"s3cr3t","promptOnInstallation":false},
			{"key":"URL","type":"plain_text","value":"https://x.example.com","promptOnInstallation":false}]}}`
		omitted := `{"localConfig":{"environment":[
			{"key":"TOKEN","type":"secret","promptOnInstallation":false},
			{"key":"URL","type":"plain_text","promptOnInstallation":false}]}}`
		prior := mapCatalogLocalConfig(t.Context(), parseCatalogResp(t, echoed), types.ObjectNull(localConfigAttrTypes))
		values := func(local types.Object) map[string]types.String {
			out := map[string]types.String{}
			for _, element := range asSet(t, local.Attributes()["environment"]).Elements() {
				attrs := asObject(t, element).Attributes()
				out[asString(t, attrs["key"]).ValueString()] = asString(t, attrs["value"])
			}
			return out
		}
		got := values(mapCatalogLocalConfig(t.Context(), parseCatalogResp(t, omitted), prior))
		if got["TOKEN"].ValueString() != "s3cr3t" {
			t.Errorf("the configured secret was dropped: %v", got["TOKEN"])
		}
		if !got["URL"].IsNull() {
			t.Errorf("a plain value the API dropped was hidden: %v", got["URL"])
		}
		if got := values(mapCatalogLocalConfig(t.Context(), parseCatalogResp(t, omitted), types.ObjectNull(localConfigAttrTypes))); !got["TOKEN"].IsNull() {
			t.Errorf("a secret appeared with nothing configured: %v", got["TOKEN"])
		}
		changed := strings.Replace(echoed, "s3cr3t", "rotated", 1)
		if got := values(mapCatalogLocalConfig(t.Context(), parseCatalogResp(t, changed), prior)); got["TOKEN"].ValueString() != "rotated" {
			t.Errorf("an echoed secret lost to the configured one: %v", got["TOKEN"])
		}
	})

	t.Run("oauth client secret", func(t *testing.T) {
		secretOf := func(remote types.Object) types.String {
			return asString(t, asObject(t, remote.Attributes()["oauth_config"]).Attributes()["client_secret"])
		}
		const stored = `"clientSecretId":"11111111-1111-4111-8111-111111111111",`
		echoed := `{"serverType":"remote","serverUrl":"https://x.example.com",` + stored + `"oauthConfig":{"client_id":"cid","client_secret":"sec"}}`
		omitted := `{"serverType":"remote","serverUrl":"https://x.example.com",` + stored + `"oauthConfig":{"client_id":"cid"}}`
		prior := mapCatalogRemoteConfig(t.Context(), parseCatalogResp(t, echoed), types.ObjectNull(remoteConfigAttrTypes))
		if got := secretOf(mapCatalogRemoteConfig(t.Context(), parseCatalogResp(t, omitted), prior)); got.ValueString() != "sec" {
			t.Errorf("the configured client secret was dropped: %v", got)
		}
		if got := secretOf(mapCatalogRemoteConfig(t.Context(), parseCatalogResp(t, omitted), types.ObjectNull(remoteConfigAttrTypes))); !got.IsNull() {
			t.Errorf("a client secret appeared with nothing configured: %v", got)
		}
		// No stored secret: the entry has none, whatever was configured.
		removed := strings.Replace(omitted, stored, "", 1)
		if got := secretOf(mapCatalogRemoteConfig(t.Context(), parseCatalogResp(t, removed), prior)); !got.IsNull() {
			t.Errorf("a removed client secret stayed in state: %v", got)
		}
	})
}

func TestCatalogEnvironmentReadsCredentialBinding(t *testing.T) {
	body := `{"localConfig":{"command":"npx","environment":[
		{"key":"SLACK_BOT_TOKEN","type":"secret","promptOnInstallation":false,"required":true,"credentialId":"slack-bot","credentialScope":"organization"},
		{"key":"SLACK_TEAM_ID","type":"plain_text","value":"T1","promptOnInstallation":false}
	]}}`
	got := mapCatalogLocalConfig(t.Context(), parseCatalogResp(t, body), types.ObjectNull(localConfigAttrTypes))
	var environment []EnvironmentVariableModel
	set, ok := got.Attributes()["environment"].(types.Set)
	if !ok {
		t.Fatalf("environment = %T, want a set", got.Attributes()["environment"])
	}
	if d := set.ElementsAs(t.Context(), &environment, false); d.HasError() {
		t.Fatal(d)
	}
	byKey := map[string]EnvironmentVariableModel{}
	for _, variable := range environment {
		byKey[variable.Key.ValueString()] = variable
	}
	token := byKey["SLACK_BOT_TOKEN"]
	if token.CredentialID.ValueString() != "slack-bot" || token.CredentialScope.ValueString() != "organization" || !token.Value.IsNull() {
		t.Fatalf("SLACK_BOT_TOKEN = %+v", token)
	}
	team := byKey["SLACK_TEAM_ID"]
	if !team.CredentialID.IsNull() || !team.CredentialScope.IsNull() {
		t.Fatalf("SLACK_TEAM_ID = %+v", team)
	}
}
