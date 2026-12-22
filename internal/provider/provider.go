package provider

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// 2m is a backstop, not a throttle: the retry helper tops out near 100s of
// cumulative wait, so this leaves headroom without papering over a hung backend.
const defaultHTTPTimeout = 2 * time.Minute

const envHTTPTimeout = "ARCHESTRA_HTTP_TIMEOUT"

// Ensure provider defined types fully satisfy framework interfaces.
var _ provider.Provider = &ArchestraProvider{}

// ArchestraProvider defines the provider implementation.
type ArchestraProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// ArchestraProviderModel describes the provider data model.
type ArchestraProviderModel struct {
	BaseURL              types.String `tfsdk:"base_url"`
	APIKey               types.String `tfsdk:"api_key"`
	APIVersionConstraint types.String `tfsdk:"api_version_constraint"`
	ServiceAccountID     types.String `tfsdk:"service_account_id"`
	OIDCToken            types.String `tfsdk:"oidc_token"`
	OIDCTokenFile        types.String `tfsdk:"oidc_token_file"`
}

func (p *ArchestraProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "archestra"
	resp.Version = p.version
}

func (p *ArchestraProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The Archestra provider lets you manage Archestra resources " +
			"(agents, MCP servers, identity providers, teams, LLM keys, security " +
			"policies, organization settings) as code. Authenticate with an API key, " +
			"or with workload identity: the provider exchanges an OIDC token from the " +
			"workload's own identity provider for a short-lived service account token. " +
			"Every configuration value can — and should — be supplied via environment " +
			"variables so secrets never enter HCL.",
		Attributes: map[string]schema.Attribute{
			"base_url": schema.StringAttribute{
				MarkdownDescription: "Base URL of the Archestra API (for example, `https://archestra.your-company.example`). " +
					"Defaults to `http://localhost:9000` if neither this attribute nor `ARCHESTRA_BASE_URL` is set. " +
					"Also reads from the `ARCHESTRA_BASE_URL` environment variable.",
				Optional: true,
			},
			"api_version_constraint": schema.StringAttribute{
				MarkdownDescription: "Optional constraint on the remote Archestra server version, for example `= 1.4.0-rc.55`. Checked using GET /health before resource operations. A constraint requires readable semantic version metadata. The provider always rejects versions below its required API floor and warns about versions outside its tested interval. This does not select the Terraform provider version. See the API compatibility guide.",
				Optional:            true,
			},
			"api_key": schema.StringAttribute{
				MarkdownDescription: "**Required for any operation that talks to the Archestra API.** Marked Optional in the schema only so the value can be supplied via the `ARCHESTRA_API_KEY` environment variable instead of inline HCL — prefer the env var to keep secrets out of source control. " +
					"Mint a key in the Archestra UI under Settings → API Keys (the value starts with `arch_`). " +
					"Not needed when `service_account_id` is set.",
				Optional:  true,
				Sensitive: true,
			},
			"service_account_id": schema.StringAttribute{
				MarkdownDescription: "ID of the service account to act as with workload identity, instead of an API key. The account needs a federated credential that trusts the OIDC token. Requires an Enterprise license. Also reads from the `ARCHESTRA_SERVICE_ACCOUNT_ID` environment variable.",
				Optional:            true,
			},
			"oidc_token": schema.StringAttribute{
				MarkdownDescription: "OIDC token to exchange for a service account token. Also reads from the `ARCHESTRA_OIDC_TOKEN` environment variable. Set this or `oidc_token_file` with `service_account_id`.",
				Optional:            true,
				Sensitive:           true,
			},
			"oidc_token_file": schema.StringAttribute{
				MarkdownDescription: "Path to a file holding the OIDC token, such as a projected Kubernetes service account token. Read again on every exchange, so a rotated token is picked up. Also reads from the `ARCHESTRA_OIDC_TOKEN_FILE` environment variable.",
				Optional:            true,
			},
		},
	}
}

func (p *ArchestraProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config ArchestraProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if config.APIVersionConstraint.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("api_version_constraint"), "Unknown Archestra API version constraint", "Set a known version constraint before configuring the provider.")
		return
	}

	// Configuration values are now available.
	baseURL := config.BaseURL.ValueString()
	apiKey := config.APIKey.ValueString()

	// If practitioner provided a configuration value for any of the
	// attributes, it must be a known value.

	if config.BaseURL.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("base_url"),
			"Unknown Archestra API Base URL",
			"The provider cannot create the Archestra API client as there is an unknown configuration value for the Archestra API base URL. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the ARCHESTRA_BASE_URL environment variable.",
		)
	}

	for attr, value := range map[string]types.String{"service_account_id": config.ServiceAccountID, "oidc_token": config.OIDCToken, "oidc_token_file": config.OIDCTokenFile} {
		if value.IsUnknown() {
			resp.Diagnostics.AddAttributeError(
				path.Root(attr),
				"Unknown Archestra workload identity setting",
				"The provider cannot authenticate while "+attr+" is unknown. Set it statically, target apply its source first, or use the matching environment variable.",
			)
		}
	}

	if config.APIKey.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_key"),
			"Unknown Archestra API Key",
			"The provider cannot create the Archestra API client as there is an unknown configuration value for the Archestra API key. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the ARCHESTRA_API_KEY environment variable.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	// Default values to environment variables, but override
	// with Terraform configuration value if set.

	if baseURL == "" {
		if envBaseURL := os.Getenv("ARCHESTRA_BASE_URL"); envBaseURL != "" {
			baseURL = envBaseURL
		} else {
			baseURL = "http://localhost:9000"
		}
	}

	if apiKey == "" {
		apiKey = os.Getenv("ARCHESTRA_API_KEY")
	}
	workload := resolveWorkloadIdentityConfig(config)
	resp.Diagnostics.Append(validateProviderAuth(apiKey, workload)...)

	if resp.Diagnostics.HasError() {
		return
	}

	httpClient, err := buildHTTPClient()
	if err != nil {
		resp.Diagnostics.AddError("Invalid "+envHTTPTimeout, err.Error())
		return
	}

	resp.Diagnostics.Append(checkAPICompatibility(ctx, httpClient, baseURL, p.version, config.APIVersionConstraint.ValueString())...)
	if resp.Diagnostics.HasError() {
		return
	}

	var workloadSource *workloadIdentityTokenSource
	if workload.serviceAccountID != "" {
		workloadSource = &workloadIdentityTokenSource{
			httpClient:       httpClient,
			baseURL:          baseURL,
			serviceAccountID: workload.serviceAccountID,
			oidcToken:        workload.oidcToken,
			oidcTokenFile:    workload.oidcTokenFile,
			now:              time.Now,
		}
		// Exchange now so a rejected token fails at configure time with a
		// clear diagnostic instead of on the first resource operation.
		if _, err := workloadSource.Token(ctx); err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("service_account_id"), "Workload identity sign-in failed", err.Error())
			return
		}
	}

	// Create a new Archestra client using the configuration values
	apiClient, err := client.NewClientWithResponses(
		baseURL,
		client.WithHTTPClient(httpClient),
		client.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
			if workloadSource == nil {
				req.Header.Set("Authorization", apiKey)
				return nil
			}
			token, err := workloadSource.Token(ctx)
			if err != nil {
				return err
			}
			req.Header.Set("Authorization", token)
			return nil
		}),
	)

	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create Archestra API Client",
			"An unexpected error occurred when creating the Archestra API client. "+
				"If the error is not clear, please contact the provider developers.\n\n"+
				"Archestra Client Error: "+err.Error(),
		)
		return
	}

	// Make the Archestra client available during DataSource and Resource
	// type Configure methods.
	resp.DataSourceData = apiClient
	resp.ResourceData = apiClient
}

func (p *ArchestraProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewAgentResource,
		NewRemoteAgentResource,
		NewVirtualAPIKeyResource,
		NewOauthClientResource,
		NewOauthClientFederatedCredentialResource,
		NewGithubPatResource,
		NewPluginResource,
		NewMarketplaceShareLinkResource,
		NewGithubAppConfigResource,
		NewKnowledgeDirectoryResource,
		NewAppResource,
		NewKnowledgeFileResource,
		NewServiceAccountResource,
		NewServiceAccountTokenResource,
		NewServiceAccountFederatedCredentialResource,
		NewWorkloadIdentityProviderResource,
		NewEnvironmentResource,
		NewProjectResource,
		NewProjectFileResource,
		NewKnowledgeBaseResource,
		NewKnowledgeConnectorResource,
		NewRoleResource,
		NewScheduleTriggerResource,
		NewWebhookTriggerResource,
		NewApiKeyResource,
		NewMcpGatewayResource,
		NewMCPServerResource,
		NewMCPServerRegistryResource,
		NewTeamResource,
		NewLlmModelResource,
		NewModelPoolResource,
		NewBlobProviderResource,
		NewCostExportResource,
		NewAutoRouterResource,
		NewOpenappaBatteryInstallResource,
		NewLimitResource,
		NewOrganizationSettingsResource,
		NewMcpRuntimeTiersResource,
		NewAgentRuntimeTiersResource,
		NewBuiltInAgentResource,
		NewLLMProviderApiKeyResource,
		NewSkillResource,
		NewRuntimeCredentialResource,
		NewIdentityProviderResource,
		NewSiteNotificationResource,
		NewGuardrailsPolicyResource,
		NewChatOpsSlackResource,
		NewChatOpsSlackAgentBotResource,
		NewChatOpsMsTeamsResource,
		NewChatOpsTelegramResource,
	}
}

func (p *ArchestraProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewTeamDataSource,
		NewBlobProviderDataSource,
		NewAgentDataSource,
		NewToolDataSource,
		NewToolsDataSource,
		NewMcpToolCallsDataSource,
		NewAutoRouterDataSource,
		NewLlmModelDataSource,
		NewModelProviderDataSource,
		NewUserDataSource,
		NewServiceAccountDataSource,
		NewEnvironmentDataSource,
		NewMcpServerDataSource,
		NewRoleDataSource,
		NewProjectDataSource,
		NewKnowledgeBaseDataSource,
		NewOauthClientDataSource,
		NewIdentityProviderDataSource,
		NewMcpRegistryEntryDataSource,
		NewSkillDataSource,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &ArchestraProvider{
			version: version,
		}
	}
}

type workloadIdentityConfig struct {
	serviceAccountID string
	oidcToken        string
	oidcTokenFile    string
}

// Attribute values win over environment variables, field by field.
func resolveWorkloadIdentityConfig(config ArchestraProviderModel) workloadIdentityConfig {
	pick := func(value types.String, env string) string {
		if v := value.ValueString(); v != "" {
			return v
		}
		return os.Getenv(env)
	}
	return workloadIdentityConfig{
		serviceAccountID: pick(config.ServiceAccountID, "ARCHESTRA_SERVICE_ACCOUNT_ID"),
		oidcToken:        pick(config.OIDCToken, "ARCHESTRA_OIDC_TOKEN"),
		oidcTokenFile:    pick(config.OIDCTokenFile, "ARCHESTRA_OIDC_TOKEN_FILE"),
	}
}

func validateProviderAuth(apiKey string, workload workloadIdentityConfig) diag.Diagnostics {
	var diags diag.Diagnostics
	hasToken := workload.oidcToken != "" || workload.oidcTokenFile != ""
	switch {
	case workload.serviceAccountID == "" && hasToken:
		diags.AddAttributeError(path.Root("service_account_id"), "Missing Archestra service account ID",
			"An OIDC token is set, but no service account to act as. Set service_account_id or the ARCHESTRA_SERVICE_ACCOUNT_ID environment variable.")
	case workload.serviceAccountID != "" && apiKey != "":
		diags.AddAttributeError(path.Root("service_account_id"), "Conflicting Archestra credentials",
			"Both an API key and a workload identity service account are set. Use one: unset api_key and ARCHESTRA_API_KEY, or unset service_account_id and ARCHESTRA_SERVICE_ACCOUNT_ID.")
	case workload.serviceAccountID != "" && !hasToken:
		diags.AddAttributeError(path.Root("oidc_token_file"), "Missing OIDC token",
			"Workload identity needs the OIDC token to exchange. Set oidc_token_file (or ARCHESTRA_OIDC_TOKEN_FILE), or oidc_token (or ARCHESTRA_OIDC_TOKEN).")
	case workload.oidcToken != "" && workload.oidcTokenFile != "":
		diags.AddAttributeError(path.Root("oidc_token"), "Conflicting OIDC token settings",
			"Set either oidc_token or oidc_token_file, not both (including their environment variables).")
	case workload.serviceAccountID == "" && apiKey == "":
		diags.AddAttributeError(path.Root("api_key"), "Missing Archestra API Key",
			"The provider cannot create the Archestra API client as there is a missing or empty value for the Archestra API key. "+
				"Set the api_key value in the configuration or use the ARCHESTRA_API_KEY environment variable, "+
				"or sign in with workload identity by setting service_account_id and oidc_token_file. "+
				"If either is already set, ensure the value is not empty.")
	}
	return diags
}

func buildHTTPClient() (*http.Client, error) {
	timeout, err := resolveHTTPTimeout(os.Getenv(envHTTPTimeout))
	if err != nil {
		return nil, err
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: newHTTPTransport(),
	}, nil
}

// http.Client treats Timeout == 0 as "no timeout" — the exact failure mode
// this setting exists to prevent — so reject zero and negatives.
func resolveHTTPTimeout(raw string) (time.Duration, error) {
	if raw == "" {
		return defaultHTTPTimeout, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s=%q is not a valid Go duration (e.g. \"30s\", \"5m\"): %w", envHTTPTimeout, raw, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("%s=%q must be positive; zero disables the timeout", envHTTPTimeout, raw)
	}
	return d, nil
}

// Cloning DefaultTransport (vs. zeroing one) is load-bearing: it preserves
// Proxy, DialContext, and idle-connection settings. &http.Transport{} silently
// breaks HTTPS_PROXY.
func newHTTPTransport() *http.Transport {
	base, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		// http.DefaultTransport is always *http.Transport in stdlib;
		// branch exists for the forcetypeassert linter.
		base = &http.Transport{}
	}
	t := base.Clone()
	t.TLSHandshakeTimeout = 10 * time.Second
	return t
}
