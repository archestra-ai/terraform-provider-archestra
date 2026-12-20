package provider

import (
	"encoding/json"
	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"time"
)

func currentCatalogAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"environment_id":                    schema.StringAttribute{Optional: true, MarkdownDescription: "Deployment environment for this catalog item."},
		"multitenant":                       schema.BoolAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown(), boolplanmodifier.RequiresReplace()}, MarkdownDescription: "Whether installations share one runtime; immutable after creation."},
		"cloned_from":                       schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}, MarkdownDescription: "Source catalog item copied when this item is created."},
		"dynamic_connection_mcp_server_id":  schema.StringAttribute{Optional: true, MarkdownDescription: "Default non-personal server connection for dynamic credential resolution."},
		"catalog_item_approval_reason":      schema.StringAttribute{Computed: true, MarkdownDescription: "Catalog item approval reason."},
		"catalog_item_approval_reviewed_at": schema.StringAttribute{Computed: true, MarkdownDescription: "Catalog item approval reviewed at."},
		"catalog_item_approval_reviewed_by": schema.StringAttribute{Computed: true, MarkdownDescription: "Catalog item approval reviewed by."},
		"catalog_item_approval_status":      schema.StringAttribute{Computed: true, MarkdownDescription: "Catalog item approval status."},
		"created_by":                        schema.StringAttribute{Computed: true, MarkdownDescription: "Creator identity metadata as JSON."},
		"created_by_service_account_id":     schema.StringAttribute{Computed: true, MarkdownDescription: "Created by service account id."},
		"deleted_at":                        schema.StringAttribute{Computed: true, MarkdownDescription: "Deleted at."},
		"deployment_name":                   schema.StringAttribute{Computed: true, MarkdownDescription: "Deployment name."},
		"catalog_reinstall_required":        schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether existing shared installations need reinstallation."},
		"tool_prefix":                       schema.StringAttribute{Computed: true, MarkdownDescription: "Prefix of this item's tool names when it is not the slugified name; null otherwise."},
		"shared_environment_ids": schema.SetAttribute{
			Optional: true, Computed: true, ElementType: types.StringType,
			PlanModifiers:       []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
			Validators:          []validator.Set{setvalidator.ValueStringsAre(stringvalidator.RegexMatches(uuidRegexp, "must be a UUID"))},
			MarkdownDescription: "IDs of further environments whose agents, MCP gateways and apps may use this server's tools, besides `environment_id`; a self-hosted server runs a copy in each. Only self-hosted and remote servers can be shared, and neither the Default environment nor `environment_id` can be listed. `[]` stops sharing; omit to leave it unmanaged.",
		},
		"aws_iam_config": schema.SingleNestedAttribute{
			Optional:            true,
			MarkdownDescription: "AWS IAM (SigV4) sign-in for a remote MCP server: each agent assumes the role as its own session.",
			Attributes: map[string]schema.Attribute{
				"role_arn": schema.StringAttribute{Required: true, MarkdownDescription: "IAM role each agent assumes."},
				"region":   schema.StringAttribute{Required: true, MarkdownDescription: "AWS region requests are signed for."},
				"service":  schema.StringAttribute{Required: true, MarkdownDescription: "SigV4 signing name of the service in front of the server, such as `bedrock-agentcore`."},
				"audience": schema.StringAttribute{Optional: true, MarkdownDescription: "Audience of the agent's JWT-SVID; the platform defaults to `sts.amazonaws.com`."},
			},
		},
		"workload_grant_config": schema.SingleNestedAttribute{
			Optional:            true,
			MarkdownDescription: "Workload Authorization Grant sign-in for a remote MCP server: each agent signs in with a grant naming it. Set `{}` to use the defaults. Replaces OAuth, enterprise-managed credentials and AWS IAM sign-in.",
			Attributes: map[string]schema.Attribute{
				"scopes":               schema.ListAttribute{Optional: true, ElementType: types.StringType, Validators: []validator.List{listvalidator.SizeAtMost(50)}, MarkdownDescription: "Scopes the grant asserts for the agent."},
				"access_token_scopes":  schema.ListAttribute{Optional: true, ElementType: types.StringType, Validators: []validator.List{listvalidator.SizeAtMost(50)}, MarkdownDescription: "Scopes requested with the access token, a subset of `scopes`; unset, none are requested."},
				"authorization_server": schema.StringAttribute{Optional: true, Validators: []validator.String{stringvalidator.LengthBetween(1, 2048)}, MarkdownDescription: "Issuer identifier of the authorization server, for a server that does not publish protected resource metadata naming it."},
				"audience":             schema.StringAttribute{Optional: true, Validators: []validator.String{stringvalidator.LengthBetween(1, 2048)}, MarkdownDescription: "Audience of the grant, when the authorization server expects one other than its issuer identifier."},
				"workload_identity_provider": schema.SingleNestedAttribute{
					Optional:            true,
					MarkdownDescription: "External workload identity provider that issues the grants in exchange for the agent's JWT-SVID (RFC 8693), in place of Archestra.",
					Attributes: map[string]schema.Attribute{
						"token_endpoint":         schema.StringAttribute{Required: true, Validators: []validator.String{stringvalidator.LengthBetween(1, 2048)}, MarkdownDescription: "Token exchange endpoint of the provider."},
						"subject_token_audience": schema.StringAttribute{Optional: true, Validators: []validator.String{stringvalidator.LengthBetween(1, 2048)}, MarkdownDescription: "Audience of the JWT-SVID sent to the provider; the platform defaults to the token endpoint's origin."},
					},
				},
			},
		},
	}
}

// WorkloadGrantConfigModel mirrors a catalog item's workloadGrantConfig.
type WorkloadGrantConfigModel struct {
	Scopes                   types.List                          `tfsdk:"scopes"`
	AccessTokenScopes        types.List                          `tfsdk:"access_token_scopes"`
	AuthorizationServer      types.String                        `tfsdk:"authorization_server"`
	Audience                 types.String                        `tfsdk:"audience"`
	WorkloadIdentityProvider *WorkloadGrantIdentityProviderModel `tfsdk:"workload_identity_provider"`
}

// WorkloadGrantIdentityProviderModel mirrors workloadGrantConfig.workloadIdentityProvider.
type WorkloadGrantIdentityProviderModel struct {
	TokenEndpoint        types.String `tfsdk:"token_endpoint"`
	SubjectTokenAudience types.String `tfsdk:"subject_token_audience"`
}

func stringListOrNull(values *[]string) types.List {
	if values == nil {
		return types.ListNull(types.StringType)
	}
	elements := make([]attr.Value, 0, len(*values))
	for _, value := range *values {
		elements = append(elements, types.StringValue(value))
	}
	return types.ListValueMust(types.StringType, elements)
}

// AwsIamConfigModel mirrors a catalog item's awsIamConfig.
type AwsIamConfigModel struct {
	RoleArn  types.String `tfsdk:"role_arn"`
	Region   types.String `tfsdk:"region"`
	Service  types.String `tfsdk:"service"`
	Audience types.String `tfsdk:"audience"`
}

func flattenCurrentCatalogFields(data *MCPServerRegistryResourceModel, response *client.GetInternalMcpCatalogItemResponse, diags *diag.Diagnostics) {
	j := response.JSON200
	data.CatalogItemApprovalReason = types.StringPointerValue(j.CatalogItemApprovalReason)
	data.CatalogItemApprovalReviewedBy = types.StringPointerValue(j.CatalogItemApprovalReviewedBy)
	data.CatalogItemApprovalStatus = types.StringPointerValue(j.CatalogItemApprovalStatus)
	data.DeploymentName = types.StringPointerValue(j.DeploymentName)
	data.CatalogReinstallRequired = types.BoolValue(j.CatalogReinstallRequired)
	data.Multitenant = types.BoolValue(j.Multitenant)
	data.ToolPrefix = types.StringPointerValue(j.ToolPrefix)
	data.AwsIamConfig = nil
	if j.AwsIamConfig != nil {
		data.AwsIamConfig = &AwsIamConfigModel{
			RoleArn:  types.StringValue(j.AwsIamConfig.RoleArn),
			Region:   types.StringValue(j.AwsIamConfig.Region),
			Service:  types.StringValue(j.AwsIamConfig.Service),
			Audience: types.StringPointerValue(j.AwsIamConfig.Audience),
		}
	}
	data.WorkloadGrantConfig = nil
	if w := j.WorkloadGrantConfig; w != nil {
		data.WorkloadGrantConfig = &WorkloadGrantConfigModel{
			Scopes:              stringListOrNull(w.Scopes),
			AccessTokenScopes:   stringListOrNull(w.AccessTokenScopes),
			AuthorizationServer: types.StringPointerValue(w.AuthorizationServer),
			Audience:            types.StringPointerValue(w.Audience),
		}
		if p := w.WorkloadIdentityProvider; p != nil {
			data.WorkloadGrantConfig.WorkloadIdentityProvider = &WorkloadGrantIdentityProviderModel{
				TokenEndpoint:        types.StringValue(p.TokenEndpoint),
				SubjectTokenAudience: types.StringPointerValue(p.SubjectTokenAudience),
			}
		}
	}
	data.CatalogItemApprovalReviewedAt = types.StringNull()
	if j.CatalogItemApprovalReviewedAt != nil {
		data.CatalogItemApprovalReviewedAt = types.StringValue(j.CatalogItemApprovalReviewedAt.Format(time.RFC3339Nano))
	}
	data.DeletedAt = types.StringNull()
	if j.DeletedAt != nil {
		data.DeletedAt = types.StringValue(j.DeletedAt.Format(time.RFC3339Nano))
	}
	data.CreatedBy = types.StringNull()
	if j.CreatedBy != nil {
		encoded, err := json.Marshal(j.CreatedBy)
		if err != nil {
			diags.AddError("Invalid Creator Metadata", "Unable to encode the catalog creator identity.")
			return
		}
		data.CreatedBy = types.StringValue(string(encoded))
	}
	data.ClonedFrom = types.StringNull()
	if j.ClonedFrom != nil {
		data.ClonedFrom = types.StringValue(j.ClonedFrom.String())
	}
	data.CreatedByServiceAccountID = types.StringNull()
	if j.CreatedByServiceAccountId != nil {
		data.CreatedByServiceAccountID = types.StringValue(j.CreatedByServiceAccountId.String())
	}
	data.DynamicConnectionMcpServerID = types.StringNull()
	if j.DynamicConnectionMcpServerId != nil {
		data.DynamicConnectionMcpServerID = types.StringValue(j.DynamicConnectionMcpServerId.String())
	}
	data.EnvironmentID = types.StringNull()
	if j.EnvironmentId != nil {
		data.EnvironmentID = types.StringValue(j.EnvironmentId.String())
	}
	shared := make([]attr.Value, 0, len(j.SharedEnvironmentIds))
	for _, id := range j.SharedEnvironmentIds {
		shared = append(shared, types.StringValue(id.String()))
	}
	data.SharedEnvironmentIDs = types.SetValueMust(types.StringType, shared)
}
