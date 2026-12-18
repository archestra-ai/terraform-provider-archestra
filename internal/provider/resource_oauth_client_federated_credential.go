package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func NewOauthClientFederatedCredentialResource() resource.Resource {
	return &OauthClientFederatedCredentialResource{}
}

type OauthClientFederatedCredentialResource struct{ client *client.ClientWithResponses }
type OauthClientFederatedCredentialResourceModel struct {
	ID              types.String `tfsdk:"id"`
	OauthClientID   types.String `tfsdk:"oauth_client_id"`
	Name            types.String `tfsdk:"name"`
	ProviderID      types.String `tfsdk:"provider_id"`
	Issuer          types.String `tfsdk:"issuer"`
	Admits          types.String `tfsdk:"admits"`
	Audience        types.String `tfsdk:"audience"`
	Subject         types.String `tfsdk:"subject"`
	ClaimConditions types.Map    `tfsdk:"claim_conditions"`
	AgentCount      types.Int64  `tfsdk:"agent_count"`
	LastUsedAt      types.String `tfsdk:"last_used_at"`
	CreatedAt       types.String `tfsdk:"created_at"`
	UpdatedAt       types.String `tfsdk:"updated_at"`
}

var oauthClientFederatedCredentialAttrSpec = []AttrSpec{
	{TFName: "oauth_client_id", Kind: Synthetic},
	{TFName: "name", JSONName: "name", Kind: Scalar},
	{TFName: "provider_id", JSONName: "providerId", Kind: Scalar, OmitOnNull: true},
	{TFName: "issuer", JSONName: "issuer", Kind: Scalar, OmitOnNull: true},
	{TFName: "admits", JSONName: "admits", Kind: Scalar, OmitOnNull: true},
	{TFName: "audience", JSONName: "audience", Kind: Scalar},
	{TFName: "subject", JSONName: "subject", Kind: Scalar},
	{TFName: "claim_conditions", JSONName: "claimConditions", Kind: Map},
}

func (r *OauthClientFederatedCredentialResource) AttrSpecs() []AttrSpec {
	return oauthClientFederatedCredentialAttrSpec
}

func (r *OauthClientFederatedCredentialResource) APIShape() any {
	return client.CreateOauthClientFederatedCredentialResponse{}
}
func (r *OauthClientFederatedCredentialResource) KnownIntentionallySkipped() []string { return nil }
func (r *OauthClientFederatedCredentialResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_oauth_client_federated_credential"
}
func (r *OauthClientFederatedCredentialResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Workload identity federation trust for an `archestra_oauth_client` with `grant_type = \"client_credentials\"`: an OIDC token from the credential's workload identity provider whose audience, subject and listed claims all match exactly can be sent as the `client_assertion` of a client credentials grant at `/api/auth/oauth2/token` instead of the client secret. With `admits = \"any_agent\"`, any agent the provider vouches for with a Workload Authorization Grant whose claims match can sign in instead. Changing the provider, audience, subject or claim conditions revokes the access tokens the credential already issued, as does destroying it. Requires an Enterprise license.", Attributes: map[string]schema.Attribute{
		"id":               schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Composite OAuth client ID and credential UUID."},
		"oauth_client_id":  schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}, MarkdownDescription: "`archestra_oauth_client` the token signs in as."},
		"name":             schema.StringAttribute{Required: true, MarkdownDescription: "Credential display name, unique within the OAuth client."},
		"provider_id":      federatedCredentialProviderIDAttribute(),
		"issuer":           federatedCredentialIssuerAttribute(),
		"admits":           schema.StringAttribute{Optional: true, Computed: true, Validators: []validator.String{stringvalidator.OneOf("subject", "any_agent")}, PlanModifiers: []planmodifier.String{admitsSubjectWhenRemoved{}}, MarkdownDescription: "Who signs in with the credential: `subject` (default), one workload with the given `audience` and `subject`, or `any_agent` the provider vouches for with a Workload Authorization Grant."},
		"audience":         schema.StringAttribute{Optional: true, MarkdownDescription: "Value the token's `aud` claim must carry, usually the Archestra URL. Required when `admits` is `subject`, unset otherwise."},
		"subject":          schema.StringAttribute{Optional: true, MarkdownDescription: "Value the token's `sub` claim must equal (for GitHub Actions, for example `repo:acme/infra:ref:refs/heads/main`). No wildcards. Required when `admits` is `subject`, unset otherwise."},
		"claim_conditions": schema.MapAttribute{Optional: true, Computed: true, ElementType: types.StringType, Default: mapdefault.StaticValue(types.MapValueMust(types.StringType, map[string]attr.Value{})), MarkdownDescription: "Other claims the token must carry, each with the exact value required (for example `job_workflow_ref` or `repository_id`). Defaults to none."},
		"agent_count":      schema.Int64Attribute{Computed: true, MarkdownDescription: "Agents admitted so far; always 0 when `admits` is `subject`."},
		"last_used_at":     schema.StringAttribute{Computed: true, MarkdownDescription: "Most recent successful sign-in with the credential."},
		"created_at":       schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Creation timestamp."},
		"updated_at":       schema.StringAttribute{Computed: true, MarkdownDescription: "Last-update timestamp."},
	}}
}
func (r *OauthClientFederatedCredentialResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.ClientWithResponses)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected API client, got %T", req.ProviderData))
		return
	}
	r.client = c
}
func (r *OauthClientFederatedCredentialResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data OauthClientFederatedCredentialResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	patch := MergePatch(ctx, req.Plan.Raw, tftypes.NewValue(req.Plan.Raw.Type(), nil), oauthClientFederatedCredentialAttrSpec, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	body, err := json.Marshal(patch)
	if err != nil {
		resp.Diagnostics.AddError("Request Encoding Failed", err.Error())
		return
	}
	result, err := r.client.CreateOauthClientFederatedCredentialWithBodyWithResponse(ctx, data.OauthClientID.ValueString(), "application/json", bytes.NewReader(body))
	if err != nil {
		resp.Diagnostics.AddError("API Error", err.Error())
		return
	}
	if result.JSON200 == nil {
		resp.Diagnostics.AddError("Federated Credential Creation Failed", fmt.Sprintf("API returned status %d: %s", result.StatusCode(), result.Body))
		return
	}
	r.flatten(ctx, &data, result.Body, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
func (r *OauthClientFederatedCredentialResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data OauthClientFederatedCredentialResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if data.ID.IsNull() || data.ID.IsUnknown() || data.ID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}
	oauthClient, credential, err := oauthClientFederatedCredentialIDs(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", err.Error())
		return
	}
	// The API has no single-credential read; a client holds at most 20.
	result, err := r.client.GetOauthClientFederatedCredentialsWithResponse(ctx, oauthClient)
	if err != nil {
		resp.Diagnostics.AddError("API Error", err.Error())
		return
	}
	if IsNotFound(result) {
		resp.State.RemoveResource(ctx)
		return
	}
	if result.JSON200 == nil {
		resp.Diagnostics.AddError("Federated Credential Read Failed", fmt.Sprintf("API returned status %d", result.StatusCode()))
		return
	}
	for _, item := range *result.JSON200 {
		if item.Id != credential {
			continue
		}
		body, err := json.Marshal(item)
		if err != nil {
			resp.Diagnostics.AddError("Response Encoding Failed", err.Error())
			return
		}
		r.flatten(ctx, &data, body, &resp.Diagnostics)
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}
	resp.State.RemoveResource(ctx)
}
func (r *OauthClientFederatedCredentialResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data OauthClientFederatedCredentialResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	patch := MergePatch(ctx, req.Plan.Raw, req.State.Raw, oauthClientFederatedCredentialAttrSpec, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	oauthClient, credential, err := oauthClientFederatedCredentialIDs(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", err.Error())
		return
	}
	body, err := json.Marshal(patch)
	if err != nil {
		resp.Diagnostics.AddError("Request Encoding Failed", err.Error())
		return
	}
	result, err := r.client.UpdateOauthClientFederatedCredentialWithBodyWithResponse(ctx, oauthClient, credential, "application/json", bytes.NewReader(body))
	if err != nil {
		resp.Diagnostics.AddError("API Error", err.Error())
		return
	}
	if result.JSON200 == nil {
		resp.Diagnostics.AddError("Federated Credential Update Failed", fmt.Sprintf("API returned status %d: %s", result.StatusCode(), result.Body))
		return
	}
	r.flatten(ctx, &data, result.Body, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
func (r *OauthClientFederatedCredentialResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data OauthClientFederatedCredentialResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	oauthClient, credential, err := oauthClientFederatedCredentialIDs(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", err.Error())
		return
	}
	result, err := r.client.DeleteOauthClientFederatedCredentialWithResponse(ctx, oauthClient, credential)
	if err != nil {
		resp.Diagnostics.AddError("API Error", err.Error())
		return
	}
	if result.StatusCode() != 200 && !IsNotFound(result) {
		resp.Diagnostics.AddError("Federated Credential Deletion Failed", fmt.Sprintf("API returned status %d", result.StatusCode()))
	}
}
func (r *OauthClientFederatedCredentialResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data OauthClientFederatedCredentialResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || data.Admits.IsUnknown() || data.Audience.IsUnknown() || data.Subject.IsUnknown() {
		return
	}
	anyAgent := data.Admits.ValueString() == "any_agent"
	for _, field := range []struct {
		name  string
		value types.String
	}{{"audience", data.Audience}, {"subject", data.Subject}} {
		switch {
		case anyAgent && !field.value.IsNull():
			resp.Diagnostics.AddAttributeError(path.Root(field.name), "Unexpected Attribute", field.name+" applies only when admits is \"subject\".")
		case !anyAgent && field.value.IsNull():
			resp.Diagnostics.AddAttributeError(path.Root(field.name), "Missing Attribute", field.name+" is required when admits is \"subject\".")
		}
	}
}

// admitsSubjectWhenRemoved plans the API default, `subject`, when `admits` is
// removed from the configuration of an existing credential. A credential read
// from a release without `admits` keeps null, so it is never sent there.
type admitsSubjectWhenRemoved struct{}

func (admitsSubjectWhenRemoved) Description(context.Context) string {
	return "Plans subject when admits is removed from an existing credential."
}
func (m admitsSubjectWhenRemoved) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}
func (admitsSubjectWhenRemoved) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if !req.ConfigValue.IsNull() || req.State.Raw.IsNull() {
		return
	}
	if req.StateValue.IsNull() {
		resp.PlanValue = types.StringNull()
		return
	}
	resp.PlanValue = types.StringValue("subject")
}

func (r *OauthClientFederatedCredentialResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if _, _, err := oauthClientFederatedCredentialIDs(req.ID); err != nil {
		resp.Diagnostics.AddError("Invalid Import ID", err.Error())
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func oauthClientFederatedCredentialIDs(id string) (string, uuid.UUID, error) {
	oauthClient, credential, found := strings.Cut(id, ":")
	if !found || oauthClient == "" {
		return "", uuid.Nil, fmt.Errorf("expected oauth_client_id:credential_uuid")
	}
	c, err := uuid.Parse(credential)
	if err != nil {
		return "", uuid.Nil, fmt.Errorf("expected oauth_client_id:credential_uuid: %w", err)
	}
	return oauthClient, c, nil
}

func (r *OauthClientFederatedCredentialResource) flatten(ctx context.Context, data *OauthClientFederatedCredentialResourceModel, body []byte, diags *diag.Diagnostics) {
	var value struct {
		ID              string            `json:"id"`
		OauthClientID   string            `json:"oauthClientId"`
		Name            string            `json:"name"`
		ProviderID      *string           `json:"providerId"`
		Issuer          string            `json:"issuer"`
		Admits          *string           `json:"admits"`
		Audience        *string           `json:"audience"`
		Subject         *string           `json:"subject"`
		ClaimConditions map[string]string `json:"claimConditions"`
		AgentCount      *int64            `json:"agentCount"`
		LastUsedAt      *string           `json:"lastUsedAt"`
		CreatedAt       string            `json:"createdAt"`
		UpdatedAt       string            `json:"updatedAt"`
	}
	if err := json.Unmarshal(body, &value); err != nil {
		diags.AddError("Invalid Federated Credential Response", err.Error())
		return
	}
	data.ID = types.StringValue(value.OauthClientID + ":" + value.ID)
	data.OauthClientID = types.StringValue(value.OauthClientID)
	data.Name = types.StringValue(value.Name)
	data.ProviderID = types.StringPointerValue(value.ProviderID)
	data.Issuer = types.StringValue(value.Issuer)
	data.Admits = types.StringPointerValue(value.Admits)
	data.Audience = types.StringPointerValue(value.Audience)
	data.Subject = types.StringPointerValue(value.Subject)
	if value.ClaimConditions == nil {
		value.ClaimConditions = map[string]string{}
	}
	conditions, d := types.MapValueFrom(ctx, types.StringType, value.ClaimConditions)
	diags.Append(d...)
	data.ClaimConditions = conditions
	data.AgentCount = types.Int64PointerValue(value.AgentCount)
	data.LastUsedAt = canonicalTokenTime(value.LastUsedAt)
	data.CreatedAt = canonicalTokenTime(&value.CreatedAt)
	data.UpdatedAt = canonicalTokenTime(&value.UpdatedAt)
}
