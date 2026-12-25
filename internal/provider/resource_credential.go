package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

var (
	_ resource.Resource                   = &RuntimeCredentialResource{}
	_ resource.ResourceWithImportState    = &RuntimeCredentialResource{}
	_ resource.ResourceWithValidateConfig = &RuntimeCredentialResource{}
)

func NewRuntimeCredentialResource() resource.Resource { return &RuntimeCredentialResource{} }

type RuntimeCredentialResource struct {
	client *client.ClientWithResponses
}

// RuntimeCredentialResourceModel models one runtime credential definition
// (a named secret slot that agent `runtime.credentials` bindings
// reference by key) plus, optionally, its organization-scoped value.
type RuntimeCredentialResourceModel struct {
	DefinitionID           types.String `tfsdk:"definition_id"`
	InitialGrants          types.Set    `tfsdk:"permissions"`
	GitlabURL              types.String `tfsdk:"gitlab_url"`
	Kind                   types.String `tfsdk:"kind"`
	AppId                  types.String `tfsdk:"app_id"`
	InstallationId         types.String `tfsdk:"installation_id"`
	GithubUrl              types.String `tfsdk:"github_url"`
	GithubClientId         types.String `tfsdk:"github_client_id"`
	GithubAppCredentialKey types.String `tfsdk:"github_app_credential_key"`
	AllowedHosts           types.Set    `tfsdk:"allowed_hosts"`

	ID                     types.String      `tfsdk:"id"`
	Key                    types.String      `tfsdk:"key"`
	Name                   types.String      `tfsdk:"name"`
	Description            types.String      `tfsdk:"description"`
	Icon                   types.String      `tfsdk:"icon"`
	AllowPersonal          types.Bool        `tfsdk:"allow_personal"`
	AllowOrganization      types.Bool        `tfsdk:"allow_organization"`
	OrganizationValue      types.String      `tfsdk:"organization_value"`
	OrganizationValueWO    types.String      `tfsdk:"organization_value_wo"`
	OrganizationValueWOVer types.String      `tfsdk:"organization_value_wo_version"`
	OrganizationConfigured types.Bool        `tfsdk:"organization_configured"`
	Labels                 []AgentLabelModel `tfsdk:"labels"`
}

func (r *RuntimeCredentialResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_credential"
}

func (r *RuntimeCredentialResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Runtime credential definition for Agent Runtime runs. Declares a named secret slot that `runtime.credentials` bindings reference by `key`; the value is deposited per-user in the UI (`allow_personal`) or once for the whole organization via `organization_value` (`allow_organization`). Supports secret slots, GitHub Apps, GitHub OAuth connections and GitLab tokens.",
		Attributes: map[string]schema.Attribute{
			"definition_id":             schema.StringAttribute{Computed: true, MarkdownDescription: "Underlying credential definition UUID for permission policies.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"permissions":               initialGrantsAttribute(),
			"kind":                      schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}, MarkdownDescription: "Credential type: secret, github_app, github_app_user, gitlab_token, or ssh_key. The value of an ssh_key is a private key without a passphrase; agents and MCP servers sign in with it over SSH and get only its public key.", Computed: true, Default: stringdefault.StaticString("secret"), Validators: []validator.String{stringvalidator.OneOf("secret", "github_app", "github_app_user", "gitlab_token", "ssh_key")}},
			"app_id":                    schema.StringAttribute{Optional: true, MarkdownDescription: "GitHub App ID."},
			"installation_id":           schema.StringAttribute{Optional: true, MarkdownDescription: "GitHub App installation ID."},
			"github_url":                schema.StringAttribute{Optional: true, MarkdownDescription: "GitHub API base URL."},
			"gitlab_url":                schema.StringAttribute{Optional: true, MarkdownDescription: "GitLab host for a GitLab-token credential definition."},
			"github_client_id":          schema.StringAttribute{Optional: true, MarkdownDescription: "GitHub App OAuth client ID."},
			"github_app_credential_key": schema.StringAttribute{Optional: true, MarkdownDescription: "Organization GitHub App credential used for personal OAuth connections."},
			"allowed_hosts": schema.SetAttribute{
				Optional: true, Computed: true, ElementType: types.StringType,
				Default:             setdefault.StaticValue(types.SetValueMust(types.StringType, []attr.Value{})),
				MarkdownDescription: "Hosts this credential may be sent to, such as `api.openai.com` or `*.example.com` (any name under `example.com`). When set, agent runs and MCP servers get a placeholder in place of the value, and Archestra adds the real value only to HTTPS requests to these hosts. Empty (the default): they get the real value. GitHub App, GitHub user and GitLab credentials always include their own service's hosts.",
				Validators: []validator.Set{
					setvalidator.SizeAtMost(50),
					setvalidator.ValueStringsAre(stringvalidator.LengthBetween(1, 253), stringvalidator.RegexMatches(
						networkPolicyDomainRegexp, "Use a lowercase host name such as api.example.com or *.example.com, without a scheme, port or path.")),
				},
			},

			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Same as `key` — the backend addresses definitions by key",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"key": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Stable credential identifier referenced by `runtime.credentials[].credential_id` (lowercase letter first; lowercase letters, numbers, dots, dashes, underscores)",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators: []validator.String{
					stringvalidator.RegexMatches(runtimeCredentialKeyRegexp, "must start with a lowercase letter and use lowercase letters, numbers, dots, dashes, or underscores"),
				},
			},
			// Renamed in place: PATCH /api/credentials/{key} accepts a new name,
			// and bindings reference the key. Replacing would also fail for a
			// credential an agent's runtime binds, which the API refuses to
			// delete.
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Human-readable credential name",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "How to obtain the credential, shown when prompting users",
			},
			"icon": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Emoji or base64 image data URL",
			},
			"allow_personal": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Each user deposits their own value (default `true`). Exactly one of `allow_personal` / `allow_organization` must be `true`.",
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"allow_organization": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				MarkdownDescription: "One organization-level value serves every user (default `false`). Exactly one of `allow_personal` / `allow_organization` must be `true`.",
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"organization_value": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "The organization-scoped secret value. Only valid with `allow_organization = true`. Write-only: the backend never echoes it, so out-of-band rotation is invisible to Terraform (out-of-band *deletion* is detected via `organization_configured`). Removing the attribute disconnects the stored value.",
			},
			"organization_value_wo": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				WriteOnly:           true,
				MarkdownDescription: "The organization-scoped secret value, never stored in plan or state. Use it in place of `organization_value`, for example with a value from an ephemeral resource. Terraform sends it when the credential is created and whenever `organization_value_wo_version` changes. Only valid with `allow_organization = true`. For a `github_app` credential, the value is `jsonencode({ privateKey = <PEM>, clientSecret = <OAuth client secret> })`.",
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("organization_value")),
					stringvalidator.AlsoRequires(path.MatchRoot("organization_value_wo_version")),
				},
			},
			"organization_value_wo_version": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Any value that identifies the current `organization_value_wo`, such as the secret version it came from. Change it to send `organization_value_wo` again. Becomes null when the backend no longer holds a value, so the next apply sends the value again.",
				Validators: []validator.String{
					stringvalidator.AlsoRequires(path.MatchRoot("organization_value_wo")),
				},
			},
			"labels": iacLabelsAttribute("credential"),
			"organization_configured": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether an organization-scoped value is currently deposited",
			},
		},
	}
}

func (r *RuntimeCredentialResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.ClientWithResponses)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.ClientWithResponses, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	r.client = c
}

// ValidateConfig enforces the backend's exactly-one-scope check constraint at
// plan time, and that `organization_value` only accompanies the organization
// scope — both otherwise surface as apply-time 400s.
func (r *RuntimeCredentialResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data RuntimeCredentialResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if data.AllowPersonal.IsUnknown() || data.AllowOrganization.IsUnknown() {
		return
	}

	// Nulls take the schema defaults (personal on, organization off).
	allowPersonal := data.AllowPersonal.IsNull() || data.AllowPersonal.ValueBool()
	allowOrganization := !data.AllowOrganization.IsNull() && data.AllowOrganization.ValueBool()

	if allowPersonal == allowOrganization {
		resp.Diagnostics.AddAttributeError(
			path.Root("allow_personal"),
			"Invalid Attribute Combination",
			"Exactly one of allow_personal and allow_organization must be true "+
				"(set allow_personal = false when enabling allow_organization).",
		)
	}
	if !data.OrganizationValue.IsNull() && !data.OrganizationValue.IsUnknown() && !allowOrganization {
		resp.Diagnostics.AddAttributeError(
			path.Root("organization_value"),
			"Invalid Attribute Combination",
			`organization_value requires allow_organization = true`,
		)
	}
	if !data.OrganizationValueWO.IsNull() && !allowOrganization {
		resp.Diagnostics.AddAttributeError(
			path.Root("organization_value_wo"),
			"Invalid Attribute Combination",
			`organization_value_wo requires allow_organization = true`,
		)
	}
}

func (r *RuntimeCredentialResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	defer finishParentCreate(ctx, r.client, "credential", "definition_id", resp)

	var plan RuntimeCredentialResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	priorNull := tftypes.NewValue(req.Plan.Schema.Type().TerraformType(ctx), nil)
	patch := MergePatch(ctx, req.Plan.Raw, priorNull, runtimeCredentialAttrSpec, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	LogPatch(ctx, "archestra_credential Create", patch, runtimeCredentialAttrSpec)

	encodeRemovedLabels(patch)
	body, err := json.Marshal(patch)
	if err != nil {
		resp.Diagnostics.AddError("Marshal Error", fmt.Sprintf("unable to marshal request body: %s", err))
		return
	}
	apiResp, err := r.client.CreateRuntimeCredentialWithBodyWithResponse(ctx, "application/json", bytes.NewReader(body))
	if err != nil {
		resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to create runtime credential: %s", err))
		return
	}
	if apiResp.StatusCode() == 404 {
		resp.Diagnostics.AddError(
			"Agent Runtime Not Enabled",
			"The backend returned 404 for the runtime-credential API. Configure an Agent Runtime backend before managing runtime credentials.",
		)
		return
	}
	if apiResp.JSON200 == nil {
		resp.Diagnostics.AddError(
			"Unexpected API Response",
			fmt.Sprintf("Expected 200 OK, got status %d: %s", apiResp.StatusCode(), string(apiResp.Body)),
		)
		return
	}

	plan.ID = types.StringValue(apiResp.JSON200.Key)
	plan.DefinitionID = types.StringValue(apiResp.JSON200.Id.String())
	plan.Description = types.StringValue(apiResp.JSON200.Description)
	planned := plan.Labels
	plan.Labels = labelsFromBody(planned, apiResp.Body, &resp.Diagnostics)
	defer func() {
		requireLabelsSaved(patch, planned, plan.Labels, "credential", &resp.Diagnostics)
	}()

	// A write-only value is only in the configuration, never in the plan.
	var writeOnly types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("organization_value_wo"), &writeOnly)...)
	if resp.Diagnostics.HasError() {
		return
	}
	value, hasValue := organizationValueToSend(plan.OrganizationValue, writeOnly)
	if hasValue {
		if !r.putOrganizationValue(ctx, plan.Key.ValueString(), value, &resp.Diagnostics) {
			// Keep the definition in state so a retry converges instead of
			// orphaning the created row.
			plan.OrganizationConfigured = types.BoolValue(false)
			plan.OrganizationValueWOVer = types.StringNull()
			resolveInitialGrants(&plan.InitialGrants)
			resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
			return
		}
		plan.OrganizationConfigured = types.BoolValue(true)
	} else {
		plan.OrganizationConfigured = types.BoolValue(false)
	}

	resolveInitialGrants(&plan.InitialGrants)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *RuntimeCredentialResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data RuntimeCredentialResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if data.ID.IsNull() || data.ID.IsUnknown() || data.ID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	view, ok := r.findByKey(ctx, data.ID.ValueString(), &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if !ok {
		resp.State.RemoveResource(ctx)
		return
	}

	data.DefinitionID = types.StringValue(view.Id.String())
	data.Kind = types.StringValue(string(view.Kind))
	optionalStringFromAPI(&data.AppId, view.AppId)
	optionalStringFromAPI(&data.InstallationId, view.InstallationId)
	optionalStringFromAPI(&data.GithubUrl, view.GithubUrl)
	optionalStringFromAPI(&data.GitlabURL, view.GitlabUrl)
	optionalStringFromAPI(&data.GithubClientId, view.GithubClientId)
	optionalStringFromAPI(&data.GithubAppCredentialKey, view.GithubAppCredentialKey)
	allowedHosts, d := types.SetValueFrom(ctx, types.StringType, view.AllowedHosts)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.AllowedHosts = allowedHosts

	data.Key = types.StringValue(view.Key)
	data.Name = types.StringValue(view.Name)
	data.Description = types.StringValue(view.Description)
	optionalStringFromAPI(&data.Icon, view.Icon)
	data.AllowPersonal = types.BoolValue(view.AllowPersonal)
	data.AllowOrganization = types.BoolValue(view.AllowOrganization)
	data.Labels = flattenAgentLabels(data.Labels, view.Labels)
	data.OrganizationConfigured = types.BoolValue(view.OrganizationConfigured)

	// The value itself is write-only (never echoed), so preserve it from
	// prior state — except when the backend no longer holds one, which must
	// surface as drift.
	if !view.OrganizationConfigured {
		data.OrganizationValue = types.StringNull()
		data.OrganizationValueWOVer = types.StringNull()
	}

	resolveInitialGrants(&data.InitialGrants)

	readParentPermissions(ctx, r.client, "credential", data.DefinitionID.ValueString(), &data.InitialGrants, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *RuntimeCredentialResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	finishPermissions := beginParentPermissionUpdate(ctx, r.client, "credential", "definition_id", req, resp)
	if resp.Diagnostics.HasError() {
		return
	}
	defer finishPermissions()

	var plan, state RuntimeCredentialResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	key := state.Key.ValueString()

	patch := MergePatch(ctx, req.Plan.Raw, req.State.Raw, runtimeCredentialAttrSpec, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	// The key, kind and connection scopes are immutable; remaining metadata,
	// the name included, uses the definition PATCH endpoint.
	if len(patch) > 0 {
		LogPatch(ctx, "archestra_credential Update", patch, runtimeCredentialAttrSpec)
		encodeRemovedLabels(patch)
		body, err := json.Marshal(patch)
		if err != nil {
			resp.Diagnostics.AddError("Marshal Error", fmt.Sprintf("unable to marshal request body: %s", err))
			return
		}
		apiResp, err := r.client.UpdateRuntimeCredentialWithBodyWithResponse(ctx, key, "application/json", bytes.NewReader(body))
		if err != nil {
			resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to update runtime credential: %s", err))
			return
		}
		if apiResp.JSON200 == nil {
			resp.Diagnostics.AddError(
				"Unexpected API Response",
				fmt.Sprintf("Expected 200 OK, got status %d: %s", apiResp.StatusCode(), string(apiResp.Body)),
			)
			return
		}
		plan.Description = types.StringValue(apiResp.JSON200.Description)
		planned := plan.Labels
		plan.Labels = labelsFromBody(planned, apiResp.Body, &resp.Diagnostics)
		requireLabelsSaved(patch, planned, plan.Labels, "credential", &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	if plan.Description.IsUnknown() {
		plan.Description = state.Description
	}

	var writeOnly types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("organization_value_wo"), &writeOnly)...)
	if resp.Diagnostics.HasError() {
		return
	}
	hadValue := !state.OrganizationValue.IsNull() || !state.OrganizationValueWOVer.IsNull()
	switch {
	case !plan.OrganizationValue.IsNull() && !plan.OrganizationValue.Equal(state.OrganizationValue):
		if !r.putOrganizationValue(ctx, key, plan.OrganizationValue.ValueString(), &resp.Diagnostics) {
			return
		}
		plan.OrganizationConfigured = types.BoolValue(true)
	case !writeOnly.IsNull() && !plan.OrganizationValueWOVer.Equal(state.OrganizationValueWOVer):
		if !r.putOrganizationValue(ctx, key, writeOnly.ValueString(), &resp.Diagnostics) {
			return
		}
		plan.OrganizationConfigured = types.BoolValue(true)
	case plan.OrganizationValue.IsNull() && writeOnly.IsNull() && hadValue:
		apiResp, err := r.client.DeleteOrganizationRuntimeCredentialConnectionWithResponse(ctx, key)
		if err != nil {
			resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to disconnect organization credential value: %s", err))
			return
		}
		if apiResp.JSON200 == nil {
			resp.Diagnostics.AddError(
				"Unexpected API Response",
				fmt.Sprintf("Expected 200 OK, got status %d: %s", apiResp.StatusCode(), string(apiResp.Body)),
			)
			return
		}
		plan.OrganizationConfigured = types.BoolValue(false)
	default:
		plan.OrganizationConfigured = state.OrganizationConfigured
	}

	resolveInitialGrants(&plan.InitialGrants)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *RuntimeCredentialResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data RuntimeCredentialResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The backend cascades stored connection values on definition delete.
	apiResp, err := r.client.DeleteRuntimeCredentialWithResponse(ctx, data.Key.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to delete runtime credential: %s", err))
		return
	}
	if apiResp.StatusCode() == 409 {
		resp.Diagnostics.AddError(
			"Runtime Credential In Use",
			"Something still uses this credential: an agent's runtime.credentials, a GitHub user credential (github_app_credential_key) that names this GitHub App, or another resource. Remove those first, then destroy.",
		)
		return
	}
	if apiResp.JSON200 == nil && apiResp.StatusCode() != 404 {
		resp.Diagnostics.AddError(
			"Unexpected API Response",
			fmt.Sprintf("Expected 200 OK or 404 Not Found, got status %d: %s", apiResp.StatusCode(), string(apiResp.Body)),
		)
	}
}

// ImportState imports by credential key. `organization_value` cannot be
// recovered (write-only) — a configured value shows one apply that re-sends it.
// `organization_value_wo_version` imports as null, so a configured
// `organization_value_wo` is sent on the first apply too.
func (r *RuntimeCredentialResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// AttrSpecs implements resourceWithAttrSpec (see specdrift_test.go).
func (r *RuntimeCredentialResource) AttrSpecs() []AttrSpec { return runtimeCredentialAttrSpec }

func (r *RuntimeCredentialResource) APIShape() any {
	return client.ListRuntimeCredentialsResponse{}
}

// KnownIntentionallySkipped — wire fields deliberately not modeled:
//   - builtIn: platform-seeded definitions only; a Terraform-created
//     definition is never built-in, so the flag carries no signal here.
//   - personalConfigured: whether the *calling API-key user* deposited a
//     personal value — caller-relative, meaningless as shared state.
func (r *RuntimeCredentialResource) KnownIntentionallySkipped() []string {
	return []string{"builtIn", "personalConfigured"}
}

// runtimeCredentialAttrSpec declares the wire shape. key/kind/allow_* only
// ever appear in Create patches (RequiresReplace keeps them out of Update
// ones). The name, description, icon and GitHub configuration fields are
// updated in place.
var runtimeCredentialAttrSpec = []AttrSpec{
	initialGrantsAttrSpec,
	{TFName: "kind", JSONName: "kind", Kind: Scalar, OmitOnNull: true},
	{TFName: "app_id", JSONName: "appId", Kind: Scalar},
	{TFName: "installation_id", JSONName: "installationId", Kind: Scalar},
	{TFName: "github_url", JSONName: "githubUrl", Kind: Scalar},
	{TFName: "gitlab_url", JSONName: "gitlabUrl", Kind: Scalar},
	{TFName: "github_client_id", JSONName: "githubClientId", Kind: Scalar},
	{TFName: "github_app_credential_key", JSONName: "githubAppCredentialKey", Kind: Scalar},
	{TFName: "allowed_hosts", JSONName: "allowedHosts", Kind: Set},

	{TFName: "key", JSONName: "key", Kind: Scalar},
	{TFName: "name", JSONName: "name", Kind: Scalar},
	{TFName: "description", JSONName: "description", Kind: Scalar, OmitOnNull: true},
	{TFName: "icon", JSONName: "icon", Kind: Scalar},
	{TFName: "allow_personal", JSONName: "allowPersonal", Kind: Scalar, OmitOnNull: true},
	{TFName: "allow_organization", JSONName: "allowOrganization", Kind: Scalar, OmitOnNull: true},
	iacLabelsAttrSpec,
	// Deposited via PUT /api/runtime-credentials/:key/organization, never
	// part of the definition body.
	{TFName: "organization_value", Kind: Synthetic, Sensitive: true},
	{TFName: "organization_value_wo", Kind: Synthetic, Sensitive: true},
	{TFName: "organization_value_wo_version", Kind: Synthetic},
}

// organizationValueToSend picks the configured organization value: the
// stored `organization_value` or the write-only `organization_value_wo`
// (ValidateConfig allows at most one).
func organizationValueToSend(stored, writeOnly types.String) (string, bool) {
	if !stored.IsNull() && !stored.IsUnknown() {
		return stored.ValueString(), true
	}
	if !writeOnly.IsNull() && !writeOnly.IsUnknown() {
		return writeOnly.ValueString(), true
	}
	return "", false
}

var runtimeCredentialKeyRegexp = regexp.MustCompile(`^[a-z][a-z0-9._-]*$`)

// runtimeCredentialView is the part of the list endpoint's element shape that
// this resource reads.
type runtimeCredentialView struct {
	AllowOrganization      bool                                                 `json:"allowOrganization"`
	AllowedHosts           []string                                             `json:"allowedHosts"`
	AllowPersonal          bool                                                 `json:"allowPersonal"`
	AppId                  *string                                              `json:"appId"`
	BuiltIn                bool                                                 `json:"builtIn"`
	Description            string                                               `json:"description"`
	GithubAppCredentialKey *string                                              `json:"githubAppCredentialKey"`
	GithubClientId         *string                                              `json:"githubClientId"`
	GithubUrl              *string                                              `json:"githubUrl"`
	GitlabUrl              *string                                              `json:"gitlabUrl"`
	Icon                   *string                                              `json:"icon"`
	Id                     openapi_types.UUID                                   `json:"id"`
	InstallationId         *string                                              `json:"installationId"`
	Key                    string                                               `json:"key"`
	Kind                   client.ListRuntimeCredentials200JSONResponseBodyKind `json:"kind"`
	Labels                 []apiLabel                                           `json:"labels"`
	Name                   string                                               `json:"name"`
	OrganizationConfigured bool                                                 `json:"organizationConfigured"`
	PersonalConfigured     bool                                                 `json:"personalConfigured"`
}

// findByKey resolves a definition and its configured-value flags from the list.
// ok=false means not found (resource gone or runtime disabled).
func (r *RuntimeCredentialResource) findByKey(ctx context.Context, key string, diags *diag.Diagnostics) (runtimeCredentialView, bool) {
	apiResp, err := r.client.ListRuntimeCredentialsWithResponse(ctx, nil)
	if err != nil {
		diags.AddError("API Error", fmt.Sprintf("Unable to list runtime credentials: %s", err))
		return runtimeCredentialView{}, false
	}
	if apiResp.StatusCode() == 404 {
		return runtimeCredentialView{}, false
	}
	if apiResp.JSON200 == nil {
		diags.AddError(
			"Unexpected API Response",
			fmt.Sprintf("Expected 200 OK, got status %d: %s", apiResp.StatusCode(), string(apiResp.Body)),
		)
		return runtimeCredentialView{}, false
	}
	var views []runtimeCredentialView
	if err := json.Unmarshal(apiResp.Body, &views); err != nil {
		diags.AddError("API Response Decode Error", "Unable to decode runtime credentials: "+err.Error())
		return runtimeCredentialView{}, false
	}
	for _, view := range views {
		if view.Key == key {
			return view, true
		}
	}
	return runtimeCredentialView{}, false
}

func (r *RuntimeCredentialResource) putOrganizationValue(ctx context.Context, key, value string, diags *diag.Diagnostics) bool {
	apiResp, err := r.client.SetOrganizationRuntimeCredentialConnectionWithResponse(ctx, key,
		client.SetOrganizationRuntimeCredentialConnectionJSONRequestBody{Value: value})
	if err != nil {
		diags.AddError("API Error", fmt.Sprintf("Unable to set organization credential value: %s", err))
		return false
	}
	if apiResp.JSON200 == nil {
		diags.AddError(
			"Unexpected API Response",
			fmt.Sprintf("Expected 200 OK setting organization credential value, got status %d: %s", apiResp.StatusCode(), string(apiResp.Body)),
		)
		return false
	}
	return true
}
