package provider

import (
	"bytes"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/float64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Current organization settings are split by their actual API write domain.
func currentOrganizationAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"keep_media_in_logs":                           schema.BoolAttribute{Optional: true, Computed: true, MarkdownDescription: "Whether request logs retain media content."},
		"agent_runtime_tiers":                          schema.StringAttribute{Computed: true, CustomType: jsontypes.NormalizedType{}, MarkdownDescription: "Stored Agent Runtime tier configuration as JSON."},
		"playwright_mcp_enabled":                       schema.BoolAttribute{Optional: true, Computed: true, MarkdownDescription: "Whether the built-in Playwright MCP browser is enabled (administrator only)."},
		"online_mcp_catalog_enabled":                   schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Whether the online MCP catalog is available."},
		"online_skill_catalog_enabled":                 schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Whether the online skill catalog is available."},
		"skill_marketplace_anonymous_access":           schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Whether anonymous users can access the skill marketplace."},
		"allow_tool_auto_assignment":                   schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Whether new tools can be assigned automatically."},
		"ocr_chat_api_key_id":                          schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Provider key used for OCR requests."},
		"ocr_model":                                    schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Model used for OCR requests."},
		"kb_bm25_k1":                                   schema.Float64Attribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Float64{float64planmodifier.UseStateForUnknown()}, MarkdownDescription: "BM25 term-frequency saturation coefficient."},
		"kb_bm25_b":                                    schema.Float64Attribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Float64{float64planmodifier.UseStateForUnknown()}, MarkdownDescription: "BM25 document-length normalization coefficient."},
		"kb_contextual_retrieval_mode":                 schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Contextual retrieval mode for knowledge chunks."},
		"default_model_id":                             schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Database ID of the default discovered LLM model."},
		"default_fast_model_id":                        schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Database ID of the faster model on `default_llm_api_key_id` used when an agent without its own `fast_model_id` forks a subagent on the `fast` tier."},
		"default_smart_model_id":                       schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Database ID of the stronger model on `default_llm_api_key_id` used when an agent without its own `smart_model_id` forks a subagent on the `smart` tier."},
		"default_auto_router_id":                       schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "ALPHA. `archestra_auto_router` ID that agents without their own model, key, pool or router run on; set null to clear. Requires auto routing to be enabled."},
		"default_model_pool_id":                        schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, Validators: []validator.String{stringvalidator.ConflictsWith(path.MatchRoot("default_model_id"), path.MatchRoot("default_llm_api_key_id"), path.MatchRoot("default_auto_router_id"))}, MarkdownDescription: "`archestra_model_pool` ID that chats and agents without their own model, key, pool or router run on, failing over across its members. The API sets `default_model_id` and `default_llm_api_key_id` to one of the members; configure those two or `default_auto_router_id` instead to leave the pool."},
		"default_member_role":                          schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Role assigned to new organization members."},
		"departing_member_owner_id":                    schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, Validators: []validator.String{stringvalidator.LengthAtLeast(1)}, MarkdownDescription: "User ID of the member who takes over what a removed member shared with others and what a deleted service account created, when whoever removes them names no new owner. When unset or ineligible, the person removing them takes over; when a service account removes them, which includes this provider using a service account's key, the longest-standing admin does."},
		"onboarding_wizard":                            schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, CustomType: jsontypes.NormalizedType{}, MarkdownDescription: "JSON configuration for onboarding wizard."},
		"icon_logo_dark":                               schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Icon logo displayed in dark mode."},
		"require_two_factor":                           schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Whether organization members must use two-factor authentication."},
		"session_max_age_seconds":                      schema.Int64Attribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}, MarkdownDescription: "Maximum authentication session age in seconds."},
		"oauth_access_token_lifetime_seconds":          schema.Int64Attribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}, MarkdownDescription: "Lifetime of issued OAuth access tokens in seconds."},
		"connection_default_mcp_gateway_id":            schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Default gateway offered to connecting clients."},
		"connection_default_client_id":                 schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Default client shown by connection setup."},
		"connection_shown_client_ids":                  schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, CustomType: jsontypes.NormalizedType{}, MarkdownDescription: "JSON configuration for connection shown client ids."},
		"connection_client_order":                      schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, CustomType: jsontypes.NormalizedType{}, MarkdownDescription: "JSON configuration for connection client order."},
		"connection_base_urls":                         connectionBaseURLSchema(),
		"connection_client_future_providers":           schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, CustomType: jsontypes.NormalizedType{}, MarkdownDescription: "JSON configuration for connection client future providers."},
		"connection_client_provider_keys":              schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, CustomType: jsontypes.NormalizedType{}, MarkdownDescription: "JSON configuration for connection client provider keys."},
		"connection_skills_enabled":                    schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Whether connection setup offers skills."},
		"connection_llm_proxy_enabled":                 schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Whether connection setup offers the LLM proxy."},
		"connection_plugins_enabled":                   schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Whether connection setup offers plugins."},
		"connection_page_hidden":                       schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Whether the connection page is hidden from members."},
		"connection_app_enabled":                       schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}, DeprecationMessage: "Archestra removed the Connect with the app switch: the connection page always offers the Archestra app. An API that no longer reports the switch ignores this attribute, and the provider keeps the configured value without effect. Remove it from your configuration.", MarkdownDescription: "Deprecated switch for offering the Archestra app on the connection page; the API ignores it."},
		"auto_routing_enabled":                         schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether auto routers route sessions (ALPHA; toggled from the auto-routing settings)."},
		"connection_runtime_handoff_enabled":           schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Whether clients can hand work to an agent runtime."},
		"connection_runtime_handoff_instructions":      schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Instructions shown during runtime handoff."},
		"model_provider_overrides":                     schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, CustomType: jsontypes.NormalizedType{}, MarkdownDescription: "JSON configuration for model provider overrides."},
		"messaging_channel_overrides":                  schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, CustomType: jsontypes.NormalizedType{}, MarkdownDescription: "JSON configuration for messaging channel overrides."},
		"knowledge_connector_overrides":                schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, CustomType: jsontypes.NormalizedType{}, MarkdownDescription: "JSON configuration for knowledge connector overrides."},
		"popular_agent_overrides":                      schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, CustomType: jsontypes.NormalizedType{}, MarkdownDescription: "JSON configuration for popular agent overrides."},
		"agent_runtime_namespace":                      schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, Validators: []validator.String{stringvalidator.LengthAtMost(63)}, MarkdownDescription: "Kubernetes namespace agent runs start in when neither the agent nor its environment names one; one of the namespaces the deployment lists. `\"\"` follows `default_environment_namespace`."},
		"agent_runtime_node_pool":                      schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, Validators: []validator.String{stringvalidator.LengthAtMost(63)}, MarkdownDescription: "Name of a node pool the deployment declares, for agent runs when neither the agent nor its environment names one. `\"\"` leaves scheduling to the cluster."},
		"agent_runtime_privileged_node_pool":           schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, Validators: []validator.String{stringvalidator.LengthAtMost(63)}, MarkdownDescription: "Name of a node pool for runs of agents with privileged mode on, when neither the agent nor its environment names one. The pool must allow privileged runs. `\"\"` uses `agent_runtime_node_pool`."},
		"mcp_server_node_pool":                         schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, Validators: []validator.String{stringvalidator.LengthAtMost(63)}, MarkdownDescription: "Name of a node pool the deployment declares, for self-hosted MCP servers whose environment names none. `\"\"` schedules them like the platform. Changing it restarts those MCP servers."},
		"default_environment_name":                     schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Name of the default deployment environment."},
		"mcp_server_namespace":                         schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Kubernetes namespace self-hosted MCP servers and code sandboxes start in when their environment names none; one of the namespaces the deployment lists. Changing it restarts those MCP servers."},
		"default_environment_namespace":                schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, DeprecationMessage: "Use mcp_server_namespace, which sets the same value.", MarkdownDescription: "Use `mcp_server_namespace`, which sets the same value. Set one of the two, not both."},
		"default_environment_description":              schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Description of the default deployment environment."},
		"default_network_policy":                       schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, CustomType: jsontypes.NormalizedType{}, MarkdownDescription: "JSON configuration for default network policy."},
		"default_environment_validation_regex":         schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Validation expression for default-environment deployment names."},
		"default_environment_trusted_image_registries": schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, CustomType: jsontypes.NormalizedType{}, MarkdownDescription: "JSON configuration for default environment trusted image registries."},
		"mcp_idle_hibernation_enabled":                 schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Whether idle MCP deployments can hibernate."},
		"default_personal_agent_access_all_tools":      schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Whether new personal agents start with access to all tools."},
		"apps_hackathon_recorder_enabled":              schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Whether the app recorder is enabled."},
		"new_apps_disabled_by_default":                 schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Whether new apps start disabled."},
		"new_apps_locked_by_default":                   schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Whether new apps start locked."},
		"allow_unauthenticated_llm_proxy_requests":     schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Whether the LLM proxy accepts requests without an Archestra credential."},
		"file_storage_blob_provider_id":                schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, Validators: []validator.String{stringvalidator.RegexMatches(logArchiveBlobProviderRegexp, "Use a lowercase canonical UUID, or \"\" to store files in the database.")}, MarkdownDescription: "UUID of the `archestra_blob_provider` that new uploaded, agent-saved, knowledge base and room files are written to; `\"\"` stores them in the database. Files already stored stay where they are."},
		"block_unpriced_models":                        schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Whether the LLM proxy refuses requests to models that have no price."},
	}
}
func currentOrganizationSpecs(domain string) []AttrSpec {
	switch domain {
	case "mcp-settings":
		return []AttrSpec{
			{TFName: "online_mcp_catalog_enabled", JSONName: "onlineMcpCatalogEnabled", Kind: Scalar},
			{TFName: "mcp_idle_hibernation_enabled", JSONName: "mcpIdleHibernationEnabled", Kind: Scalar},
			{TFName: "default_personal_agent_access_all_tools", JSONName: "defaultPersonalAgentAccessAllTools", Kind: Scalar},
		}
	case "skills-settings":
		return []AttrSpec{
			{TFName: "online_skill_catalog_enabled", JSONName: "onlineSkillCatalogEnabled", Kind: Scalar},
			{TFName: "skill_marketplace_anonymous_access", JSONName: "skillMarketplaceAnonymousAccess", Kind: Scalar},
		}
	case "security-settings":
		return []AttrSpec{
			{TFName: "keep_media_in_logs", JSONName: "keepMediaInLogs", Kind: Scalar, OmitOnNull: true},
			{TFName: "playwright_mcp_enabled", JSONName: "playwrightMcpEnabled", Kind: Scalar, OmitOnNull: true},
			{TFName: "allow_tool_auto_assignment", JSONName: "allowToolAutoAssignment", Kind: Scalar},
			{TFName: "apps_hackathon_recorder_enabled", JSONName: "appsHackathonRecorderEnabled", Kind: Scalar},
			{TFName: "new_apps_disabled_by_default", JSONName: "newAppsDisabledByDefault", Kind: Scalar},
			{TFName: "new_apps_locked_by_default", JSONName: "newAppsLockedByDefault", Kind: Scalar},
			{TFName: "allow_unauthenticated_llm_proxy_requests", JSONName: "allowUnauthenticatedLlmProxyRequests", Kind: Scalar},
			{TFName: "block_unpriced_models", JSONName: "blockUnpricedModels", Kind: Scalar, OmitOnNull: true},
			{TFName: "file_storage_blob_provider_id", JSONName: "fileStorageBlobProviderId", Kind: Scalar, OmitOnNull: true, Encoder: emptyStringAsNull},
		}
	case "knowledge-settings":
		return []AttrSpec{
			{TFName: "ocr_chat_api_key_id", JSONName: "ocrChatApiKeyId", Kind: Scalar},
			{TFName: "ocr_model", JSONName: "ocrModel", Kind: Scalar},
			{TFName: "kb_bm25_k1", JSONName: "kbBm25K1", Kind: Scalar},
			{TFName: "kb_bm25_b", JSONName: "kbBm25B", Kind: Scalar},
			{TFName: "kb_contextual_retrieval_mode", JSONName: "kbContextualRetrievalMode", Kind: Scalar},
		}
	case "agent-settings":
		return []AttrSpec{
			{TFName: "default_model_id", JSONName: "defaultModelId", Kind: Scalar},
			{TFName: "default_fast_model_id", JSONName: "defaultFastModelId", Kind: Scalar},
			{TFName: "default_smart_model_id", JSONName: "defaultSmartModelId", Kind: Scalar},
			{TFName: "default_auto_router_id", JSONName: "defaultAutoRouterId", Kind: Scalar},
			{TFName: "default_model_pool_id", JSONName: "defaultModelPoolId", Kind: Scalar},
		}
	case "auth-settings":
		return []AttrSpec{
			{TFName: "default_member_role", JSONName: "defaultMemberRole", Kind: Scalar},
			{TFName: "departing_member_owner_id", JSONName: "departingMemberOwnerId", Kind: Scalar},
			{TFName: "require_two_factor", JSONName: "requireTwoFactor", Kind: Scalar},
			{TFName: "session_max_age_seconds", JSONName: "sessionMaxAgeSeconds", Kind: Scalar},
			{TFName: "oauth_access_token_lifetime_seconds", JSONName: "oauthAccessTokenLifetimeSeconds", Kind: Scalar},
			iacManagedLabelAttrSpec,
		}
	case "appearance-settings":
		return []AttrSpec{
			{TFName: "onboarding_wizard", JSONName: "onboardingWizard", Kind: Scalar, Encoder: organizationJSONSetting},
			{TFName: "icon_logo_dark", JSONName: "iconLogoDark", Kind: Scalar},
		}
	case "connection-settings":
		return []AttrSpec{
			{TFName: "connection_default_mcp_gateway_id", JSONName: "connectionDefaultMcpGatewayId", Kind: Scalar},
			{TFName: "connection_default_client_id", JSONName: "connectionDefaultClientId", Kind: Scalar},
			{TFName: "connection_shown_client_ids", JSONName: "connectionShownClientIds", Kind: Scalar, Encoder: organizationJSONSetting},
			{TFName: "connection_client_order", JSONName: "connectionClientOrder", Kind: Scalar, Encoder: organizationJSONSetting},
			{TFName: "connection_base_urls", JSONName: "connectionBaseUrls", Kind: List, Children: connectionBaseURLSpecs},
			{TFName: "connection_client_future_providers", JSONName: "connectionClientFutureProviders", Kind: Scalar, Encoder: organizationJSONSetting},
			{TFName: "connection_client_provider_keys", JSONName: "connectionClientProviderKeys", Kind: Scalar, Encoder: organizationJSONSetting},
			{TFName: "connection_skills_enabled", JSONName: "connectionSkillsEnabled", Kind: Scalar},
			{TFName: "connection_llm_proxy_enabled", JSONName: "connectionLlmProxyEnabled", Kind: Scalar},
			{TFName: "connection_plugins_enabled", JSONName: "connectionPluginsEnabled", Kind: Scalar},
			{TFName: "connection_page_hidden", JSONName: "connectionPageHidden", Kind: Scalar, OmitOnNull: true},
			{TFName: "connection_app_enabled", JSONName: "connectionAppEnabled", Kind: Scalar, OmitOnNull: true},
			{TFName: "connection_runtime_handoff_enabled", JSONName: "connectionRuntimeHandoffEnabled", Kind: Scalar},
			{TFName: "connection_runtime_handoff_instructions", JSONName: "connectionRuntimeHandoffInstructions", Kind: Scalar},
		}
	case "integration-settings":
		return []AttrSpec{
			{TFName: "model_provider_overrides", JSONName: "modelProviderOverrides", Kind: Scalar, Encoder: organizationJSONSetting},
			{TFName: "messaging_channel_overrides", JSONName: "messagingChannelOverrides", Kind: Scalar, Encoder: organizationJSONSetting},
			{TFName: "knowledge_connector_overrides", JSONName: "knowledgeConnectorOverrides", Kind: Scalar, Encoder: organizationJSONSetting},
			{TFName: "popular_agent_overrides", JSONName: "popularAgentOverrides", Kind: Scalar, Encoder: organizationJSONSetting},
		}
	case "default-environment":
		return []AttrSpec{
			{TFName: "default_environment_name", JSONName: "name", Kind: Scalar},
			{TFName: "mcp_server_namespace", JSONName: "namespace", Kind: Scalar},
			// The earlier name of mcp_server_namespace. planMcpServerNamespace
			// gives the two one planned value, so both write the same field.
			{TFName: "default_environment_namespace", JSONName: "namespace", Kind: Scalar},
			{TFName: "default_environment_description", JSONName: "description", Kind: Scalar},
			{TFName: "default_network_policy", JSONName: "networkPolicy", Kind: Scalar, Encoder: organizationJSONSetting},
			{TFName: "default_environment_validation_regex", JSONName: "validationRegex", Kind: Scalar},
			{TFName: "default_environment_trusted_image_registries", JSONName: "trustedImageRegistries", Kind: Scalar, Encoder: organizationJSONSetting},
		}
	case "kubernetes-defaults":
		return []AttrSpec{
			{TFName: "agent_runtime_namespace", JSONName: "agentRuntimeNamespace", Kind: Scalar, OmitOnNull: true, Encoder: emptyStringAsNull},
			{TFName: "agent_runtime_node_pool", JSONName: "agentRuntimeNodePool", Kind: Scalar, OmitOnNull: true, Encoder: emptyStringAsNull},
			{TFName: "agent_runtime_privileged_node_pool", JSONName: "agentRuntimePrivilegedNodePool", Kind: Scalar, OmitOnNull: true, Encoder: emptyStringAsNull},
			{TFName: "mcp_server_node_pool", JSONName: "mcpServerNodePool", Kind: Scalar, OmitOnNull: true, Encoder: emptyStringAsNull},
		}
	}
	return nil
}
func allCurrentOrganizationSpecs() []AttrSpec {
	var result []AttrSpec
	for _, domain := range []string{"mcp-settings", "skills-settings", "security-settings", "knowledge-settings", "agent-settings", "auth-settings", "appearance-settings", "connection-settings", "integration-settings", "default-environment", "kubernetes-defaults"} {
		result = append(result, currentOrganizationSpecs(domain)...)
	}
	return result
}
func organizationJSONSetting(value any) any {
	if text, ok := value.(string); ok {
		return json.RawMessage(text)
	}
	return value
}
func flattenCurrentOrganizationSettings(data *OrganizationSettingsResourceModel, body []byte, diags *diag.Diagnostics) {
	var values map[string]json.RawMessage
	if err := json.Unmarshal(body, &values); err != nil {
		diags.AddError("Invalid Organization Response", "Unable to decode organization settings.")
		return
	}
	flattenIacManagedLabel(data, values, diags)
	if diags.HasError() {
		return
	}

	{
		var value *bool
		if raw := values["keepMediaInLogs"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for keepMediaInLogs.")
				return
			}
		}
		data.KeepMediaInLogs = types.BoolPointerValue(value)
	}
	data.AgentRuntimeTiers = jsontypes.NewNormalizedNull()
	if raw := values["agentRuntimeTiers"]; len(raw) > 0 && string(raw) != "null" {
		value, err := normalizedOrganizationJSON(raw)
		if err != nil {
			diags.AddError("Invalid Organization Response", "Unable to decode agentRuntimeTiers.")
			return
		}
		data.AgentRuntimeTiers = value
	}
	{
		var value *bool
		if raw := values["playwrightMcpEnabled"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for playwrightMcpEnabled.")
				return
			}
		}
		data.PlaywrightMcpEnabled = types.BoolPointerValue(value)
	}
	{
		var value *bool
		if raw := values["onlineMcpCatalogEnabled"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for onlineMcpCatalogEnabled.")
				return
			}
		}
		data.OnlineMcpCatalogEnabled = types.BoolPointerValue(value)
	}
	{
		var value *bool
		if raw := values["onlineSkillCatalogEnabled"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for onlineSkillCatalogEnabled.")
				return
			}
		}
		data.OnlineSkillCatalogEnabled = types.BoolPointerValue(value)
	}
	{
		var value *bool
		if raw := values["skillMarketplaceAnonymousAccess"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for skillMarketplaceAnonymousAccess.")
				return
			}
		}
		data.SkillMarketplaceAnonymousAccess = types.BoolPointerValue(value)
	}
	{
		var value *bool
		if raw := values["allowToolAutoAssignment"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for allowToolAutoAssignment.")
				return
			}
		}
		data.AllowToolAutoAssignment = types.BoolPointerValue(value)
	}
	{
		var value *string
		if raw := values["ocrChatApiKeyId"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for ocrChatApiKeyId.")
				return
			}
		}
		data.OcrChatApiKeyId = types.StringPointerValue(value)
	}
	{
		var value *string
		if raw := values["ocrModel"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for ocrModel.")
				return
			}
		}
		data.OcrModel = types.StringPointerValue(value)
	}
	{
		var value *float64
		if raw := values["kbBm25K1"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for kbBm25K1.")
				return
			}
		}
		data.KbBm25K1 = types.Float64PointerValue(value)
	}
	{
		var value *float64
		if raw := values["kbBm25B"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for kbBm25B.")
				return
			}
		}
		data.KbBm25B = types.Float64PointerValue(value)
	}
	{
		var value *string
		if raw := values["kbContextualRetrievalMode"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for kbContextualRetrievalMode.")
				return
			}
		}
		data.KbContextualRetrievalMode = types.StringPointerValue(value)
	}
	{
		var value *string
		if raw := values["defaultModelId"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for defaultModelId.")
				return
			}
		}
		data.DefaultModelId = types.StringPointerValue(value)
	}
	{
		var value *string
		if raw := values["defaultFastModelId"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for defaultFastModelId.")
				return
			}
		}
		data.DefaultFastModelId = types.StringPointerValue(value)
	}
	{
		var value *string
		if raw := values["defaultSmartModelId"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for defaultSmartModelId.")
				return
			}
		}
		data.DefaultSmartModelId = types.StringPointerValue(value)
	}
	{
		var value *string
		if raw := values["defaultAutoRouterId"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for defaultAutoRouterId.")
				return
			}
		}
		data.DefaultAutoRouterId = types.StringPointerValue(value)
	}
	{
		var value *string
		if raw := values["defaultModelPoolId"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for defaultModelPoolId.")
				return
			}
		}
		data.DefaultModelPoolId = types.StringPointerValue(value)
	}
	{
		var value *string
		if raw := values["defaultMemberRole"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for defaultMemberRole.")
				return
			}
		}
		data.DefaultMemberRole = types.StringPointerValue(value)
	}
	{
		var value *string
		if raw := values["departingMemberOwnerId"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for departingMemberOwnerId.")
				return
			}
		}
		data.DepartingMemberOwnerId = types.StringPointerValue(value)
	}
	if raw := values["onboardingWizard"]; len(raw) > 0 && string(raw) != "null" {
		value, err := normalizedOrganizationJSON(raw)
		if err != nil {
			diags.AddError("Invalid Organization Response", "Unable to normalize JSON settings.")
			return
		}
		data.OnboardingWizard = value
	} else if data.OnboardingWizard.ValueString() != "null" {
		data.OnboardingWizard = jsontypes.NewNormalizedNull()
	}
	{
		var value *string
		if raw := values["iconLogoDark"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for iconLogoDark.")
				return
			}
		}
		data.IconLogoDark = types.StringPointerValue(value)
	}
	{
		var value *bool
		if raw := values["requireTwoFactor"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for requireTwoFactor.")
				return
			}
		}
		data.RequireTwoFactor = types.BoolPointerValue(value)
	}
	{
		var value *int64
		if raw := values["sessionMaxAgeSeconds"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for sessionMaxAgeSeconds.")
				return
			}
		}
		data.SessionMaxAgeSeconds = types.Int64PointerValue(value)
	}
	{
		var value *int64
		if raw := values["oauthAccessTokenLifetimeSeconds"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for oauthAccessTokenLifetimeSeconds.")
				return
			}
		}
		data.OauthAccessTokenLifetimeSeconds = types.Int64PointerValue(value)
	}
	{
		var value *string
		if raw := values["connectionDefaultMcpGatewayId"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for connectionDefaultMcpGatewayId.")
				return
			}
		}
		data.ConnectionDefaultMcpGatewayId = types.StringPointerValue(value)
	}
	{
		var value *string
		if raw := values["connectionDefaultClientId"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for connectionDefaultClientId.")
				return
			}
		}
		data.ConnectionDefaultClientId = types.StringPointerValue(value)
	}
	if raw := values["connectionShownClientIds"]; len(raw) > 0 && string(raw) != "null" {
		value, err := normalizedOrganizationJSON(raw)
		if err != nil {
			diags.AddError("Invalid Organization Response", "Unable to normalize JSON settings.")
			return
		}
		data.ConnectionShownClientIds = value
	} else if data.ConnectionShownClientIds.ValueString() != "null" {
		data.ConnectionShownClientIds = jsontypes.NewNormalizedNull()
	}
	if raw := values["connectionClientOrder"]; len(raw) > 0 && string(raw) != "null" {
		value, err := normalizedOrganizationJSON(raw)
		if err != nil {
			diags.AddError("Invalid Organization Response", "Unable to normalize JSON settings.")
			return
		}
		data.ConnectionClientOrder = value
	} else if data.ConnectionClientOrder.ValueString() != "null" {
		data.ConnectionClientOrder = jsontypes.NewNormalizedNull()
	}
	flattenConnectionBaseURLs(&data.ConnectionBaseUrls, values["connectionBaseUrls"], diags)
	if diags.HasError() {
		return
	}
	if raw := values["connectionClientFutureProviders"]; len(raw) > 0 && string(raw) != "null" {
		value, err := normalizedOrganizationJSON(raw)
		if err != nil {
			diags.AddError("Invalid Organization Response", "Unable to normalize JSON settings.")
			return
		}
		data.ConnectionClientFutureProviders = value
	} else if data.ConnectionClientFutureProviders.ValueString() != "null" {
		data.ConnectionClientFutureProviders = jsontypes.NewNormalizedNull()
	}
	if raw := values["connectionClientProviderKeys"]; len(raw) > 0 && string(raw) != "null" {
		value, err := normalizedOrganizationJSON(raw)
		if err != nil {
			diags.AddError("Invalid Organization Response", "Unable to normalize JSON settings.")
			return
		}
		data.ConnectionClientProviderKeys = value
	} else if data.ConnectionClientProviderKeys.ValueString() != "null" {
		data.ConnectionClientProviderKeys = jsontypes.NewNormalizedNull()
	}
	{
		var value *bool
		if raw := values["connectionSkillsEnabled"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for connectionSkillsEnabled.")
				return
			}
		}
		data.ConnectionSkillsEnabled = types.BoolPointerValue(value)
	}
	{
		var value *bool
		if raw := values["connectionLlmProxyEnabled"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for connectionLlmProxyEnabled.")
				return
			}
		}
		data.ConnectionLlmProxyEnabled = types.BoolPointerValue(value)
	}
	{
		var value *bool
		if raw := values["connectionPluginsEnabled"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for connectionPluginsEnabled.")
				return
			}
		}
		data.ConnectionPluginsEnabled = types.BoolPointerValue(value)
	}
	{
		var value *bool
		if raw := values["connectionPageHidden"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for connectionPageHidden.")
				return
			}
		}
		data.ConnectionPageHidden = types.BoolPointerValue(value)
	}
	{
		var value *bool
		if raw := values["connectionAppEnabled"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for connectionAppEnabled.")
				return
			}
			data.ConnectionAppEnabled = types.BoolPointerValue(value)
		} else if data.ConnectionAppEnabled.IsUnknown() {
			// An API without the retired switch does not report it; keep the
			// configured value so applies stay consistent.
			data.ConnectionAppEnabled = types.BoolNull()
		}
	}
	{
		var value *bool
		if raw := values["autoRoutingEnabled"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for autoRoutingEnabled.")
				return
			}
		}
		data.AutoRoutingEnabled = types.BoolPointerValue(value)
	}
	{
		var value *bool
		if raw := values["connectionRuntimeHandoffEnabled"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for connectionRuntimeHandoffEnabled.")
				return
			}
		}
		data.ConnectionRuntimeHandoffEnabled = types.BoolPointerValue(value)
	}
	{
		var value *string
		if raw := values["connectionRuntimeHandoffInstructions"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for connectionRuntimeHandoffInstructions.")
				return
			}
		}
		data.ConnectionRuntimeHandoffInstructions = types.StringPointerValue(value)
	}
	if raw := values["modelProviderOverrides"]; len(raw) > 0 && string(raw) != "null" {
		value, err := normalizedOrganizationJSON(raw)
		if err != nil {
			diags.AddError("Invalid Organization Response", "Unable to normalize JSON settings.")
			return
		}
		data.ModelProviderOverrides = value
	} else if data.ModelProviderOverrides.ValueString() != "null" {
		data.ModelProviderOverrides = jsontypes.NewNormalizedNull()
	}
	if raw := values["messagingChannelOverrides"]; len(raw) > 0 && string(raw) != "null" {
		value, err := normalizedOrganizationJSON(raw)
		if err != nil {
			diags.AddError("Invalid Organization Response", "Unable to normalize JSON settings.")
			return
		}
		data.MessagingChannelOverrides = value
	} else if data.MessagingChannelOverrides.ValueString() != "null" {
		data.MessagingChannelOverrides = jsontypes.NewNormalizedNull()
	}
	if raw := values["knowledgeConnectorOverrides"]; len(raw) > 0 && string(raw) != "null" {
		value, err := normalizedOrganizationJSON(raw)
		if err != nil {
			diags.AddError("Invalid Organization Response", "Unable to normalize JSON settings.")
			return
		}
		data.KnowledgeConnectorOverrides = value
	} else if data.KnowledgeConnectorOverrides.ValueString() != "null" {
		data.KnowledgeConnectorOverrides = jsontypes.NewNormalizedNull()
	}
	if raw := values["popularAgentOverrides"]; len(raw) > 0 && string(raw) != "null" {
		value, err := normalizedOrganizationJSON(raw)
		if err != nil {
			diags.AddError("Invalid Organization Response", "Unable to normalize JSON settings.")
			return
		}
		data.PopularAgentOverrides = value
	} else if data.PopularAgentOverrides.ValueString() != "null" {
		data.PopularAgentOverrides = jsontypes.NewNormalizedNull()
	}
	{
		var value *string
		if raw := values["defaultEnvironmentName"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for defaultEnvironmentName.")
				return
			}
		}
		data.DefaultEnvironmentName = types.StringPointerValue(value)
	}
	{
		var value *string
		if raw := values["defaultEnvironmentNamespace"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for defaultEnvironmentNamespace.")
				return
			}
		}
		data.DefaultEnvironmentNamespace = types.StringPointerValue(value)
		data.McpServerNamespace = types.StringPointerValue(value)
	}
	{
		var value *string
		if raw := values["defaultEnvironmentDescription"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for defaultEnvironmentDescription.")
				return
			}
		}
		data.DefaultEnvironmentDescription = types.StringPointerValue(value)
	}
	if raw := values["defaultNetworkPolicy"]; len(raw) > 0 && string(raw) != "null" {
		value, err := normalizedOrganizationJSON(raw)
		if err != nil {
			diags.AddError("Invalid Organization Response", "Unable to normalize JSON settings.")
			return
		}
		data.DefaultNetworkPolicy = value
	} else if data.DefaultNetworkPolicy.ValueString() != "null" {
		data.DefaultNetworkPolicy = jsontypes.NewNormalizedNull()
	}
	{
		var value *string
		if raw := values["defaultEnvironmentValidationRegex"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for defaultEnvironmentValidationRegex.")
				return
			}
		}
		data.DefaultEnvironmentValidationRegex = types.StringPointerValue(value)
	}
	if raw := values["defaultEnvironmentTrustedImageRegistries"]; len(raw) > 0 && string(raw) != "null" {
		value, err := normalizedOrganizationJSON(raw)
		if err != nil {
			diags.AddError("Invalid Organization Response", "Unable to normalize JSON settings.")
			return
		}
		data.DefaultEnvironmentTrustedImageRegistries = value
	} else if data.DefaultEnvironmentTrustedImageRegistries.ValueString() != "null" {
		data.DefaultEnvironmentTrustedImageRegistries = jsontypes.NewNormalizedNull()
	}
	{
		var value *bool
		if raw := values["mcpIdleHibernationEnabled"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for mcpIdleHibernationEnabled.")
				return
			}
		}
		data.McpIdleHibernationEnabled = types.BoolPointerValue(value)
	}
	{
		var value *bool
		if raw := values["defaultPersonalAgentAccessAllTools"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for defaultPersonalAgentAccessAllTools.")
				return
			}
		}
		data.DefaultPersonalAgentAccessAllTools = types.BoolPointerValue(value)
	}
	{
		var value *bool
		if raw := values["appsHackathonRecorderEnabled"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for appsHackathonRecorderEnabled.")
				return
			}
		}
		data.AppsHackathonRecorderEnabled = types.BoolPointerValue(value)
	}
	{
		var value *bool
		if raw := values["newAppsDisabledByDefault"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for newAppsDisabledByDefault.")
				return
			}
		}
		data.NewAppsDisabledByDefault = types.BoolPointerValue(value)
	}
	{
		var value *bool
		if raw := values["newAppsLockedByDefault"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for newAppsLockedByDefault.")
				return
			}
		}
		data.NewAppsLockedByDefault = types.BoolPointerValue(value)
	}
	{
		var value *bool
		if raw := values["allowUnauthenticatedLlmProxyRequests"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for allowUnauthenticatedLlmProxyRequests.")
				return
			}
		}
		data.AllowUnauthenticatedLlmProxyRequests = types.BoolPointerValue(value)
	}
	{
		var value *bool
		if raw := values["blockUnpricedModels"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &value); err != nil {
				diags.AddError("Invalid Organization Response", "Unexpected type for blockUnpricedModels.")
				return
			}
		}
		data.BlockUnpricedModels = types.BoolPointerValue(value)
	}
	// The database, stored as null, reads as "" so it can be configured and
	// compared; a release without the setting leaves it null.
	if raw, ok := values["fileStorageBlobProviderId"]; ok {
		var value *string
		if err := json.Unmarshal(raw, &value); err != nil {
			diags.AddError("Invalid Organization Response", "Unexpected type for fileStorageBlobProviderId.")
			return
		}
		if value == nil {
			value = new(string)
		}
		data.FileStorageBlobProviderID = types.StringPointerValue(value)
	} else {
		data.FileStorageBlobProviderID = types.StringNull()
	}
	// Null means "no default of its own" and reads as "" so it can be
	// configured and compared; a release without the setting leaves it null.
	for _, field := range []struct {
		json   string
		target *types.String
	}{
		{"agentRuntimeNamespace", &data.AgentRuntimeNamespace},
		{"agentRuntimeNodePool", &data.AgentRuntimeNodePool},
		{"agentRuntimePrivilegedNodePool", &data.AgentRuntimePrivilegedNodePool},
		{"mcpServerNodePool", &data.McpServerNodePool},
	} {
		raw, ok := values[field.json]
		if !ok {
			*field.target = types.StringNull()
			continue
		}
		var value *string
		if err := json.Unmarshal(raw, &value); err != nil {
			diags.AddError("Invalid Organization Response", "Unexpected type for "+field.json+".")
			return
		}
		if value == nil {
			value = new(string)
		}
		*field.target = types.StringPointerValue(value)
	}
}

// emptyStringAsNull sends "" as null, for settings where null selects the default.
func emptyStringAsNull(value any) any {
	if value == "" {
		return nil
	}
	return value
}

func normalizedOrganizationJSON(raw json.RawMessage) (jsontypes.Normalized, error) {
	var value any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return jsontypes.NewNormalizedNull(), err
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return jsontypes.NewNormalizedNull(), err
	}
	return jsontypes.NewNormalizedValue(string(encoded)), nil
}
