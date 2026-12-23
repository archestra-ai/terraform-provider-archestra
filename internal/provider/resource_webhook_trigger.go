package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"time"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var _ resource.Resource = &WebhookTriggerResource{}
var _ resource.ResourceWithImportState = &WebhookTriggerResource{}
var _ resource.ResourceWithValidateConfig = &WebhookTriggerResource{}

func NewWebhookTriggerResource() resource.Resource {
	return &WebhookTriggerResource{}
}

type WebhookTriggerResource struct {
	client *client.ClientWithResponses
}

type WebhookTriggerResourceModel struct {
	ID                         types.String `tfsdk:"id"`
	Name                       types.String `tfsdk:"name"`
	AgentID                    types.String `tfsdk:"agent_id"`
	SignatureScheme            types.String `tfsdk:"signature_scheme"`
	Hmac                       types.Object `tfsdk:"hmac"`
	SecretWO                   types.String `tfsdk:"secret_wo"`
	SecretWOVersion            types.String `tfsdk:"secret_wo_version"`
	PreviousSecretValidSeconds types.Int64  `tfsdk:"previous_secret_valid_seconds"`
	Instructions               types.String `tfsdk:"instructions"`
	Fields                     types.Map    `tfsdk:"fields"`
	Filters                    types.Map    `tfsdk:"filters"`
	GroupFields                types.List   `tfsdk:"group_fields"`
	CooldownSeconds            types.Int64  `tfsdk:"cooldown_seconds"`
	DedupWindowSeconds         types.Int64  `tfsdk:"dedup_window_seconds"`
	Enabled                    types.Bool   `tfsdk:"enabled"`
	ServiceAccountID           types.String `tfsdk:"service_account_id"`
	ActorUserID                types.String `tfsdk:"actor_user_id"`
	URL                        types.String `tfsdk:"url"`
	HasSecret                  types.Bool   `tfsdk:"has_secret"`
	CreatedAt                  types.String `tfsdk:"created_at"`
}

var webhookTriggerHmacAttrTypes = map[string]attr.Type{
	"signature_header":   types.StringType,
	"signature_prefix":   types.StringType,
	"timestamp_header":   types.StringType,
	"delivery_id_header": types.StringType,
}

// The API stores header names in lower case, so a mixed-case name would read
// back changed.
var webhookHeaderNameValidator = stringvalidator.RegexMatches(
	regexp.MustCompile(`^[a-z0-9_-]{1,100}$`),
	"must be a header name in lower case: letters, digits, dashes and underscores",
)

var webhookTriggerAttrSpec = []AttrSpec{
	{TFName: "name", JSONName: "name", Kind: Scalar},
	{TFName: "agent_id", JSONName: "agentId", Kind: Scalar},
	{TFName: "signature_scheme", JSONName: "signatureScheme", Kind: Scalar},
	{TFName: "hmac", JSONName: "hmac", Kind: AtomicObject, Children: []AttrSpec{
		{TFName: "signature_header", JSONName: "signatureHeader", Kind: Scalar},
		{TFName: "signature_prefix", JSONName: "signaturePrefix", Kind: Scalar},
		{TFName: "timestamp_header", JSONName: "timestampHeader", Kind: Scalar},
		{TFName: "delivery_id_header", JSONName: "deliveryIdHeader", Kind: Scalar},
	}},
	{TFName: "secret_wo", Kind: Synthetic, Sensitive: true},
	{TFName: "secret_wo_version", Kind: Synthetic},
	{TFName: "previous_secret_valid_seconds", Kind: Synthetic},
	{TFName: "instructions", JSONName: "instructions", Kind: Scalar},
	{TFName: "fields", JSONName: "fields", Kind: Map},
	{TFName: "filters", JSONName: "filters", Kind: Map},
	{TFName: "group_fields", JSONName: "groupFields", Kind: List},
	{TFName: "cooldown_seconds", JSONName: "cooldownSeconds", Kind: Scalar},
	{TFName: "dedup_window_seconds", JSONName: "dedupWindowSeconds", Kind: Scalar},
	{TFName: "enabled", JSONName: "enabled", Kind: Scalar},
	{TFName: "service_account_id", JSONName: "serviceAccountId", Kind: Scalar, CreateOnly: true},
}

func (r *WebhookTriggerResource) AttrSpecs() []AttrSpec { return webhookTriggerAttrSpec }
func (r *WebhookTriggerResource) APIShape() any         { return client.GetWebhookTriggerResponse{} }

// KnownIntentionallySkipped lists response fields with no attribute: the
// organization is the caller's, the timestamps and previous-secret state
// change on every delivery or rotation, and would only make plans noisy.
func (r *WebhookTriggerResource) KnownIntentionallySkipped() []string {
	return []string{"organizationId", "updatedAt", "lastDeliveryAt", "hasPreviousSecret", "previousSecretExpiresAt"}
}

// webhookTriggerAPIResponse mirrors one trigger as the Get, Create and
// Update endpoints return it.
type webhookTriggerAPIResponse struct {
	ID                 string              `json:"id"`
	Name               string              `json:"name"`
	AgentID            string              `json:"agentId"`
	SignatureScheme    string              `json:"signatureScheme"`
	Hmac               *webhookTriggerHmac `json:"hmac"`
	Instructions       string              `json:"instructions"`
	Fields             map[string]string   `json:"fields"`
	Filters            map[string][]string `json:"filters"`
	GroupFields        []string            `json:"groupFields"`
	CooldownSeconds    *int64              `json:"cooldownSeconds"`
	DedupWindowSeconds *int64              `json:"dedupWindowSeconds"`
	Enabled            bool                `json:"enabled"`
	ServiceAccountID   *string             `json:"serviceAccountId"`
	ActorUserID        string              `json:"actorUserId"`
	URL                string              `json:"url"`
	HasSecret          bool                `json:"hasSecret"`
	CreatedAt          time.Time           `json:"createdAt"`
}

type webhookTriggerHmac struct {
	SignatureHeader  string  `json:"signatureHeader"`
	SignaturePrefix  *string `json:"signaturePrefix"`
	TimestampHeader  *string `json:"timestampHeader"`
	DeliveryIDHeader *string `json:"deliveryIdHeader"`
}

func (r *WebhookTriggerResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_webhook_trigger"
}

func (r *WebhookTriggerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	emptyStrings := types.ListValueMust(types.StringType, []attr.Value{})
	resp.Schema = schema.Schema{
		MarkdownDescription: "A URL that starts an agent run for each signed event another app posts to it. Each delivery is checked against the trigger's signing secret, and only the payload values named in `fields` reach the agent. Requires an Enterprise license. The signing secret is write-only: set it with `secret_wo` and `secret_wo_version`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Webhook trigger identifier.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Human-readable name of the trigger.",
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"agent_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "ID of the internal agent (`agent_type = \"agent\"`) each delivery runs.",
				Validators:          []validator.String{stringvalidator.RegexMatches(uuidRegexp, "must be a UUID")},
			},
			"signature_scheme": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "How the sender signs its deliveries: `standard_webhooks` (the Standard Webhooks specification) or `hmac_sha256` (an HMAC-SHA256 in a header that `hmac` names). Changing it needs a new secret, so change `secret_wo_version` in the same apply.",
				Validators:          []validator.String{stringvalidator.OneOf("standard_webhooks", "hmac_sha256")},
			},
			"hmac": schema.SingleNestedAttribute{
				Optional:            true,
				MarkdownDescription: "Where an `hmac_sha256` sender puts its signature, and what it signs. Required with `hmac_sha256`, and not allowed with `standard_webhooks`. Header names are in lower case.",
				Attributes: map[string]schema.Attribute{
					"signature_header": schema.StringAttribute{
						Required:            true,
						MarkdownDescription: "Header holding the signature, as hex or base64 (for example `x-hub-signature-256`).",
						Validators:          []validator.String{webhookHeaderNameValidator},
					},
					"signature_prefix": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "Text before the signature in its header, such as `sha256=`.",
						Validators:          []validator.String{stringvalidator.LengthBetween(1, 32)},
					},
					"timestamp_header": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "Header holding a Unix timestamp the sender signs with the body, as `<timestamp>:<body>`. A timestamp more than five minutes off is refused. Unset: the body alone is signed.",
						Validators:          []validator.String{webhookHeaderNameValidator},
					},
					"delivery_id_header": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "Header holding the sender's ID for a delivery, so a retry is recognized. Unset: retries are recognized by identical signed bytes only.",
						Validators:          []validator.String{webhookHeaderNameValidator},
					},
				},
			},
			"secret_wo":         writeOnlyString("", "secret_wo_version", "trigger", "Signing secret the sender uses (`standard_webhooks`: `whsec_` followed by base64; `hmac_sha256`: at least 16 characters)"),
			"secret_wo_version": writeOnlyVersion([]path.Expression{path.MatchRoot("secret_wo")}, "trigger", "", false),
			"previous_secret_valid_seconds": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "When `secret_wo_version` changes, how many seconds the replaced secret still verifies deliveries, so the sender can be switched over without dropping any. Defaults to 0: the replaced secret stops working at once.",
				Validators:          []validator.Int64{int64validator.Between(0, 7*24*3600)},
			},
			"instructions": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "What the agent is asked to do. Each run's message is these instructions followed by the delivery's field values.",
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"fields": schema.MapAttribute{
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             mapdefault.StaticValue(types.MapValueMust(types.StringType, map[string]attr.Value{})),
				MarkdownDescription: "Values copied from each payload into the run's message: field name to JSON Pointer (for example `issue_url = \"/data/issue/web_url\"`). Only these values reach the agent, never the whole payload. Each must be a string, number or boolean of at most 500 characters.",
			},
			"filters": schema.MapAttribute{
				Optional:            true,
				Computed:            true,
				ElementType:         types.ListType{ElemType: types.StringType},
				Default:             mapdefault.StaticValue(types.MapValueMust(types.ListType{ElemType: types.StringType}, map[string]attr.Value{})),
				MarkdownDescription: "Deliveries to act on: JSON Pointer to the values allowed there. A delivery starts a run only when every pointer holds one of its values (numbers and booleans compare as text); others are answered and ignored.",
			},
			"group_fields": schema.ListAttribute{
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             listdefault.StaticValue(emptyStrings),
				MarkdownDescription: "Names from `fields` whose values make a cooldown group, such as an alert's agent ID. Empty: one group for the whole trigger.",
			},
			"cooldown_seconds": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "After a run starts, deliveries of the same group are recorded and ignored for this many seconds. Unset: no cooldown.",
				Validators:          []validator.Int64{int64validator.AtLeast(1)},
			},
			"dedup_window_seconds": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "For senders without a delivery ID: a delivery whose field values equal one accepted within this many seconds is ignored. Unset: no such check.",
				Validators:          []validator.Int64{int64validator.AtLeast(1)},
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether deliveries start runs. Disabled, the URL answers as if it did not exist.",
			},
			"service_account_id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "ID of the service account the trigger runs as. Omit to run as the identity that applies; when that is a service account, its ID is read back here. The applying identity must be able to issue the account credentials, and the account must be able to use the agent. A trigger never changes who it runs as, so changing this replaces the trigger.",
				Validators:          []validator.String{stringvalidator.RegexMatches(uuidRegexp, "must be a UUID")},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
			},
			"actor_user_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "ID of the principal the trigger runs as.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"url": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Where the sender posts its deliveries.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"has_secret": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether the trigger holds a signing secret. False after an import until `secret_wo_version` is set.",
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Creation timestamp (RFC 3339).",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

// ValidateConfig checks that hmac is set exactly with the hmac_sha256 scheme.
func (r *WebhookTriggerResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var scheme types.String
	var hmac types.Object
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("signature_scheme"), &scheme)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("hmac"), &hmac)...)
	if resp.Diagnostics.HasError() || scheme.IsUnknown() || scheme.IsNull() || hmac.IsUnknown() {
		return
	}
	switch {
	case scheme.ValueString() == "hmac_sha256" && hmac.IsNull():
		resp.Diagnostics.AddAttributeError(path.Root("hmac"), "Missing HMAC Settings",
			"Set `hmac` with at least `signature_header` when `signature_scheme` is `hmac_sha256`.")
	case scheme.ValueString() == "standard_webhooks" && !hmac.IsNull():
		resp.Diagnostics.AddAttributeError(path.Root("hmac"), "Unexpected HMAC Settings",
			"Standard Webhooks headers are fixed. Remove `hmac`, or set `signature_scheme` to `hmac_sha256`.")
	}
}

func (r *WebhookTriggerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *WebhookTriggerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data WebhookTriggerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	priorNull := tftypes.NewValue(req.Plan.Schema.Type().TerraformType(ctx), nil)
	patch := MergePatch(ctx, req.Plan.Raw, priorNull, webhookTriggerAttrSpec, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	secret, ok := configString(ctx, req.Config, path.Root("secret_wo"), &resp.Diagnostics)
	if !ok || !writeOnlyDue(data.SecretWOVersion, types.StringNull(), true) {
		resp.Diagnostics.AddAttributeError(
			path.Root("secret_wo"),
			"Missing Signing Secret",
			"Set `secret_wo` and `secret_wo_version` when creating a webhook trigger: a trigger without a secret cannot verify, or run, any delivery.",
		)
		return
	}
	patch["secret"] = secret
	LogPatch(ctx, "archestra_webhook_trigger Create", patch, webhookTriggerAttrSpec)

	bodyBytes, err := json.Marshal(patch)
	if err != nil {
		resp.Diagnostics.AddError("Marshal Error", fmt.Sprintf("Unable to marshal request body: %s", err))
		return
	}
	apiResp, err := r.client.CreateWebhookTriggerWithBodyWithResponse(ctx, "application/json", bytes.NewReader(bodyBytes))
	if err != nil {
		resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to create webhook trigger: %s", err))
		return
	}
	if apiResp.JSON200 == nil {
		resp.Diagnostics.AddError(
			"Unexpected API Response",
			fmt.Sprintf("Expected 200 OK, got status %d: %s", apiResp.StatusCode(), string(apiResp.Body)),
		)
		return
	}
	if !flattenWebhookTriggerBody(&data, apiResp.Body, &resp.Diagnostics) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WebhookTriggerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data WebhookTriggerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if data.ID.IsNull() || data.ID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}
	id, err := uuid.Parse(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", err.Error())
		return
	}
	apiResp, err := r.client.GetWebhookTriggerWithResponse(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to read webhook trigger: %s", err))
		return
	}
	if IsNotFound(apiResp) {
		resp.State.RemoveResource(ctx)
		return
	}
	if apiResp.JSON200 == nil {
		resp.Diagnostics.AddError(
			"Unexpected API Response",
			fmt.Sprintf("Expected 200 OK, got status %d: %s", apiResp.StatusCode(), string(apiResp.Body)),
		)
		return
	}
	if !flattenWebhookTriggerBody(&data, apiResp.Body, &resp.Diagnostics) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WebhookTriggerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, prior WebhookTriggerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id, err := uuid.Parse(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", err.Error())
		return
	}

	patch := MergePatch(ctx, req.Plan.Raw, req.State.Raw, webhookTriggerAttrSpec, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if writeOnlyDue(data.SecretWOVersion, prior.SecretWOVersion, false) {
		secret, ok := configString(ctx, req.Config, path.Root("secret_wo"), &resp.Diagnostics)
		if !ok {
			resp.Diagnostics.AddAttributeError(
				path.Root("secret_wo"),
				"Missing Signing Secret",
				"`secret_wo_version` changed, so set the new secret in `secret_wo`.",
			)
			return
		}
		patch["secret"] = secret
		if !data.PreviousSecretValidSeconds.IsNull() {
			patch["previousSecretValidSeconds"] = data.PreviousSecretValidSeconds.ValueInt64()
		}
	}
	if len(patch) == 0 {
		// Only previous_secret_valid_seconds (sent with a new secret) or
		// the version unset changed: refresh the computed attributes.
		apiResp, gerr := r.client.GetWebhookTriggerWithResponse(ctx, id)
		if gerr != nil {
			resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to refresh webhook trigger: %s", gerr))
			return
		}
		if apiResp.JSON200 == nil {
			resp.Diagnostics.AddError(
				"Unexpected API Response",
				fmt.Sprintf("Expected 200 OK, got status %d: %s", apiResp.StatusCode(), string(apiResp.Body)),
			)
			return
		}
		if !flattenWebhookTriggerBody(&data, apiResp.Body, &resp.Diagnostics) {
			return
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}
	LogPatch(ctx, "archestra_webhook_trigger Update", patch, webhookTriggerAttrSpec)

	bodyBytes, err := json.Marshal(patch)
	if err != nil {
		resp.Diagnostics.AddError("Marshal Error", err.Error())
		return
	}
	apiResp, err := r.client.UpdateWebhookTriggerWithBodyWithResponse(ctx, id, "application/json", bytes.NewReader(bodyBytes))
	if err != nil {
		resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to update webhook trigger: %s", err))
		return
	}
	if IsNotFound(apiResp) {
		resp.Diagnostics.AddError(
			"Resource Deleted Outside Terraform",
			"The webhook trigger was deleted on the backend between refresh and apply. Re-run `terraform apply`.",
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
	if !flattenWebhookTriggerBody(&data, apiResp.Body, &resp.Diagnostics) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WebhookTriggerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data WebhookTriggerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id, err := uuid.Parse(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", err.Error())
		return
	}
	apiResp, err := r.client.DeleteWebhookTriggerWithResponse(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError("API Error", fmt.Sprintf("Unable to delete webhook trigger: %s", err))
		return
	}
	if apiResp.JSON200 == nil && !IsNotFound(apiResp) {
		resp.Diagnostics.AddError(
			"Unexpected API Response",
			fmt.Sprintf("Expected 200 OK or 404 Not Found, got status %d: %s", apiResp.StatusCode(), string(apiResp.Body)),
		)
	}
}

func (r *WebhookTriggerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// flattenWebhookTriggerBody decodes a trigger response into state. Returns
// false after appending diagnostics on a decode failure.
func flattenWebhookTriggerBody(data *WebhookTriggerResourceModel, body []byte, diags *diag.Diagnostics) bool {
	var src webhookTriggerAPIResponse
	if err := json.Unmarshal(body, &src); err != nil {
		diags.AddError("API Response Decode Error", "Unable to decode webhook trigger response: "+err.Error())
		return false
	}

	fields := make(map[string]attr.Value, len(src.Fields))
	for name, pointer := range src.Fields {
		fields[name] = types.StringValue(pointer)
	}
	filters := make(map[string]attr.Value, len(src.Filters))
	for pointer, values := range src.Filters {
		elems := make([]attr.Value, len(values))
		for i, value := range values {
			elems[i] = types.StringValue(value)
		}
		filters[pointer] = types.ListValueMust(types.StringType, elems)
	}
	groupFields := make([]attr.Value, len(src.GroupFields))
	for i, name := range src.GroupFields {
		groupFields[i] = types.StringValue(name)
	}

	data.ID = types.StringValue(src.ID)
	data.Name = types.StringValue(src.Name)
	data.AgentID = types.StringValue(src.AgentID)
	data.SignatureScheme = types.StringValue(src.SignatureScheme)
	data.Hmac = types.ObjectNull(webhookTriggerHmacAttrTypes)
	if src.Hmac != nil {
		data.Hmac = types.ObjectValueMust(webhookTriggerHmacAttrTypes, map[string]attr.Value{
			"signature_header":   types.StringValue(src.Hmac.SignatureHeader),
			"signature_prefix":   types.StringPointerValue(src.Hmac.SignaturePrefix),
			"timestamp_header":   types.StringPointerValue(src.Hmac.TimestampHeader),
			"delivery_id_header": types.StringPointerValue(src.Hmac.DeliveryIDHeader),
		})
	}
	data.Instructions = types.StringValue(src.Instructions)
	data.Fields = types.MapValueMust(types.StringType, fields)
	data.Filters = types.MapValueMust(types.ListType{ElemType: types.StringType}, filters)
	data.GroupFields = types.ListValueMust(types.StringType, groupFields)
	data.CooldownSeconds = types.Int64PointerValue(src.CooldownSeconds)
	data.DedupWindowSeconds = types.Int64PointerValue(src.DedupWindowSeconds)
	data.Enabled = types.BoolValue(src.Enabled)
	data.ServiceAccountID = types.StringPointerValue(src.ServiceAccountID)
	data.ActorUserID = types.StringValue(src.ActorUserID)
	data.URL = types.StringValue(src.URL)
	data.HasSecret = types.BoolValue(src.HasSecret)
	data.CreatedAt = types.StringValue(src.CreatedAt.Format(time.RFC3339))
	return true
}
