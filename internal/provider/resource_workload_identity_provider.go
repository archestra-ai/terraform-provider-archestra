package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var (
	_ resource.ResourceWithImportState    = &WorkloadIdentityProviderResource{}
	_ resource.ResourceWithValidateConfig = &WorkloadIdentityProviderResource{}
)

func NewWorkloadIdentityProviderResource() resource.Resource {
	return &WorkloadIdentityProviderResource{}
}

type WorkloadIdentityProviderResource struct{ client *client.ClientWithResponses }

type WorkloadIdentityProviderResourceModel struct {
	ID        types.String         `tfsdk:"id"`
	Name      types.String         `tfsdk:"name"`
	Issuer    types.String         `tfsdk:"issuer"`
	KeySource types.String         `tfsdk:"key_source"`
	JwksURL   types.String         `tfsdk:"jwks_url"`
	Jwks      jsontypes.Normalized `tfsdk:"jwks"`
	CreatedAt types.String         `tfsdk:"created_at"`
	UpdatedAt types.String         `tfsdk:"updated_at"`
}

var workloadIdentityProviderAttrSpec = []AttrSpec{
	{TFName: "name", JSONName: "name", Kind: Scalar},
	{TFName: "issuer", JSONName: "issuer", Kind: Scalar},
	{TFName: "key_source", JSONName: "keySource", Kind: Scalar},
	{TFName: "jwks_url", JSONName: "jwksUrl", Kind: Scalar},
	{TFName: "jwks", JSONName: "jwks", Kind: Scalar, Encoder: organizationJSONSetting},
}

func (r *WorkloadIdentityProviderResource) AttrSpecs() []AttrSpec {
	return workloadIdentityProviderAttrSpec
}
func (r *WorkloadIdentityProviderResource) APIShape() any {
	return client.GetWorkloadIdentityProviderResponse{}
}
func (r *WorkloadIdentityProviderResource) KnownIntentionallySkipped() []string {
	// The credentials naming the provider, each managed by its own resource.
	return []string{"trustedBy"}
}

func (r *WorkloadIdentityProviderResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workload_identity_provider"
}

func (r *WorkloadIdentityProviderResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Token issuer the organization trusts for workload identity federation, and where its signing keys come from. " +
			"`archestra_service_account_federated_credential` and `archestra_oauth_client_federated_credential` name it with `provider_id`. " +
			"Changing the issuer or keys revokes every token issued through the credentials that name it. The API refuses to delete a provider while a credential names it. Requires an Enterprise license.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Provider UUID."},
			"name": schema.StringAttribute{Required: true, Validators: []validator.String{stringvalidator.LengthBetween(1, 256)},
				MarkdownDescription: "Display name, unique within the organization."},
			"issuer": schema.StringAttribute{Required: true, Validators: []validator.String{stringvalidator.LengthBetween(1, 2048)},
				MarkdownDescription: "Issuer URL, compared exactly with a token's `iss` claim; unique within the organization."},
			"key_source": schema.StringAttribute{Required: true, Validators: []validator.String{stringvalidator.OneOf("issuer_metadata", "jwks_url", "inline_jwks")},
				MarkdownDescription: "Where the signing keys come from: `issuer_metadata` (the issuer's OIDC discovery document), `jwks_url` or `inline_jwks`."},
			"jwks_url": schema.StringAttribute{Optional: true, Validators: []validator.String{stringvalidator.LengthBetween(1, 2048)},
				MarkdownDescription: "JWK Set URL; required with `key_source = \"jwks_url\"`, unset otherwise."},
			"jwks": schema.StringAttribute{Optional: true, CustomType: jsontypes.NormalizedType{},
				MarkdownDescription: "JWK Set of RSA or EC public keys as JSON (`{\"keys\": [...]}`); required with `key_source = \"inline_jwks\"`, unset otherwise."},
			"created_at": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Creation timestamp."},
			"updated_at": schema.StringAttribute{Computed: true, MarkdownDescription: "Last-update timestamp."},
		},
	}
}

func (r *WorkloadIdentityProviderResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *WorkloadIdentityProviderResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data WorkloadIdentityProviderResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || data.KeySource.IsUnknown() || data.JwksURL.IsUnknown() || data.Jwks.IsUnknown() {
		return
	}
	source := data.KeySource.ValueString()
	for _, field := range []struct {
		name, source string
		set          bool
	}{{"jwks_url", "jwks_url", !data.JwksURL.IsNull()}, {"jwks", "inline_jwks", !data.Jwks.IsNull()}} {
		switch {
		case source == field.source && !field.set:
			resp.Diagnostics.AddAttributeError(path.Root(field.name), "Missing Attribute", fmt.Sprintf("%s is required when key_source is %q.", field.name, field.source))
		case source != field.source && field.set:
			resp.Diagnostics.AddAttributeError(path.Root(field.name), "Unexpected Attribute", fmt.Sprintf("%s applies only when key_source is %q.", field.name, field.source))
		}
	}
}

func (r *WorkloadIdentityProviderResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data WorkloadIdentityProviderResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	patch := MergePatch(ctx, req.Plan.Raw, tftypes.NewValue(req.Plan.Raw.Type(), nil), workloadIdentityProviderAttrSpec, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	body, err := json.Marshal(patch)
	if err != nil {
		resp.Diagnostics.AddError("Request Encoding Failed", err.Error())
		return
	}
	result, err := r.client.CreateWorkloadIdentityProviderWithBodyWithResponse(ctx, "application/json", bytes.NewReader(body))
	if err != nil {
		resp.Diagnostics.AddError("API Error", err.Error())
		return
	}
	if result.JSON200 == nil {
		resp.Diagnostics.AddError("Workload Identity Provider Creation Failed", fmt.Sprintf("API returned status %d: %s", result.StatusCode(), result.Body))
		return
	}
	flattenWorkloadIdentityProvider(&data, result.Body, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WorkloadIdentityProviderResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data WorkloadIdentityProviderResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if data.ID.IsNull() || data.ID.IsUnknown() || data.ID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}
	id, err := uuid.Parse(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", err.Error())
		return
	}
	result, err := r.client.GetWorkloadIdentityProviderWithResponse(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError("API Error", err.Error())
		return
	}
	if IsNotFound(result) {
		resp.State.RemoveResource(ctx)
		return
	}
	if result.JSON200 == nil {
		resp.Diagnostics.AddError("Workload Identity Provider Read Failed", fmt.Sprintf("API returned status %d: %s", result.StatusCode(), result.Body))
		return
	}
	flattenWorkloadIdentityProvider(&data, result.Body, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WorkloadIdentityProviderResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data WorkloadIdentityProviderResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id, err := uuid.Parse(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", err.Error())
		return
	}
	patch := MergePatch(ctx, req.Plan.Raw, req.State.Raw, workloadIdentityProviderAttrSpec, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	LogPatch(ctx, "workload identity provider update", patch, workloadIdentityProviderAttrSpec)
	body, err := json.Marshal(patch)
	if err != nil {
		resp.Diagnostics.AddError("Request Encoding Failed", err.Error())
		return
	}
	result, err := r.client.UpdateWorkloadIdentityProviderWithBodyWithResponse(ctx, id, "application/json", bytes.NewReader(body))
	if err != nil {
		resp.Diagnostics.AddError("API Error", err.Error())
		return
	}
	if result.JSON200 == nil {
		resp.Diagnostics.AddError("Workload Identity Provider Update Failed", fmt.Sprintf("API returned status %d: %s", result.StatusCode(), result.Body))
		return
	}
	flattenWorkloadIdentityProvider(&data, result.Body, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WorkloadIdentityProviderResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data WorkloadIdentityProviderResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id, err := uuid.Parse(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", err.Error())
		return
	}
	result, err := r.client.DeleteWorkloadIdentityProviderWithResponse(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError("API Error", err.Error())
		return
	}
	if result.StatusCode() != 200 && !IsNotFound(result) {
		resp.Diagnostics.AddError("Workload Identity Provider Deletion Failed", fmt.Sprintf("API returned status %d: %s", result.StatusCode(), result.Body))
	}
}

func (r *WorkloadIdentityProviderResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if _, err := uuid.Parse(req.ID); err != nil {
		resp.Diagnostics.AddError("Invalid Import ID", "expected the provider UUID: "+err.Error())
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func flattenWorkloadIdentityProvider(data *WorkloadIdentityProviderResourceModel, body []byte, diags *diag.Diagnostics) {
	var value struct {
		ID        string          `json:"id"`
		Name      string          `json:"name"`
		Issuer    string          `json:"issuer"`
		KeySource string          `json:"keySource"`
		JwksURL   *string         `json:"jwksUrl"`
		Jwks      json.RawMessage `json:"jwks"`
		CreatedAt string          `json:"createdAt"`
		UpdatedAt string          `json:"updatedAt"`
	}
	if err := json.Unmarshal(body, &value); err != nil {
		diags.AddError("Invalid Workload Identity Provider Response", err.Error())
		return
	}
	data.ID = types.StringValue(value.ID)
	data.Name = types.StringValue(value.Name)
	data.Issuer = types.StringValue(value.Issuer)
	data.KeySource = types.StringValue(value.KeySource)
	data.JwksURL = types.StringPointerValue(value.JwksURL)
	data.Jwks = jsontypes.NewNormalizedNull()
	if len(value.Jwks) > 0 && string(value.Jwks) != "null" {
		// The API stores the set as jsonb, which reorders keys; sorting them
		// keeps an import equal to a configuration written in sorted order.
		var jwks any
		if err := json.Unmarshal(value.Jwks, &jwks); err != nil {
			diags.AddError("Invalid Workload Identity Provider Response", err.Error())
			return
		}
		canonical, err := json.Marshal(jwks)
		if err != nil {
			diags.AddError("Invalid Workload Identity Provider Response", err.Error())
			return
		}
		data.Jwks = jsontypes.NewNormalizedValue(string(canonical))
	}
	data.CreatedAt = canonicalTokenTime(&value.CreatedAt)
	data.UpdatedAt = canonicalTokenTime(&value.UpdatedAt)
}
