package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// The log archive lives behind its own endpoint (/api/organization/log-archive,
// Archestra 1.5.0-rc.51+), not on the organization. Like the defaults, it is
// unmanaged until configured, so older releases and readers without access
// work as before.
const logArchiveAttribute = "log_archive_blob_provider_id"

var logArchiveBlobProviderRegexp = regexp.MustCompile(`^$|` + strings.TrimPrefix(canonicalUUIDRegexp.String(), "^"))

func logArchiveBlobProviderAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		Computed:            true,
		PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		Validators:          []validator.String{stringvalidator.RegexMatches(logArchiveBlobProviderRegexp, "Use a lowercase canonical UUID, or \"\" to stop archiving.")},
		MarkdownDescription: "UUID of the `archestra_blob_provider` that the content of LLM and MCP logs moves to once it is older than the deployment's `ARCHESTRA_LOG_ARCHIVE_AFTER_DAYS` (Settings → LLM → Archive old logs). The logs stay listed and open as before; their content is read back from the provider. `\"\"` stops archiving, and content already archived stays readable. Omit to leave it unmanaged. Requires an Enterprise license.",
	}
}

func (r *OrganizationSettingsResource) readLogArchive(ctx context.Context, data *OrganizationSettingsResourceModel, diags *diag.Diagnostics) {
	managed := !data.LogArchiveBlobProviderID.IsNull() && !data.LogArchiveBlobProviderID.IsUnknown()
	result, err := r.client.GetLogArchiveWithResponse(ctx)
	if err != nil {
		diags.AddError("Log archive read failed", err.Error())
		return
	}
	if (result.StatusCode() == 403 || result.StatusCode() == 404) && !managed {
		data.LogArchiveBlobProviderID = types.StringNull()
		return
	}
	if result.JSON200 == nil {
		logArchiveStatusError("read", result.StatusCode(), result.Body, diags)
		return
	}
	var picked *string
	if result.JSON200.BlobProviderId != nil {
		id := result.JSON200.BlobProviderId.String()
		picked = &id
	}
	data.LogArchiveBlobProviderID = logArchiveStateValue(managed, picked)
}

// logArchiveStateValue maps the picked provider to state. None picked reads as
// "" when the attribute is managed, so a provider cleared in the app shows up
// as a diff against a configured UUID.
func logArchiveStateValue(managed bool, picked *string) types.String {
	if picked != nil {
		return types.StringValue(*picked)
	}
	if managed {
		return types.StringValue("")
	}
	return types.StringNull()
}

func (r *OrganizationSettingsResource) applyLogArchive(ctx context.Context, plan, prior tftypes.Value, diags *diag.Diagnostics) {
	desired := lookupOrNull(plan, logArchiveAttribute)
	if !desired.IsKnown() || desired.IsNull() || desired.Equal(lookupOrNull(prior, logArchiveAttribute)) {
		return
	}
	var id string
	if err := desired.As(&id); err != nil {
		diags.AddError("Invalid log archive blob provider", err.Error())
		return
	}
	encoded, err := json.Marshal(logArchiveRequest(id))
	if err != nil {
		diags.AddError("Request Encoding Failed", err.Error())
		return
	}
	result, err := r.client.UpdateLogArchiveWithBodyWithResponse(ctx, "application/json", bytes.NewReader(encoded))
	if err != nil {
		diags.AddError("Log archive update failed", err.Error())
		return
	}
	if result.StatusCode() != 200 {
		logArchiveStatusError("update", result.StatusCode(), result.Body, diags)
	}
}

// logArchiveRequest turns "" into null, which stops archiving.
func logArchiveRequest(id string) map[string]*string {
	if id == "" {
		return map[string]*string{"blobProviderId": nil}
	}
	return map[string]*string{"blobProviderId": &id}
}

func logArchiveStatusError(action string, status int, body []byte, diags *diag.Diagnostics) {
	if status == 404 {
		diags.AddError("Log archive unavailable", "This Archestra release has no log archive; log_archive_blob_provider_id needs 1.5.0-rc.51 or later. "+string(body))
		return
	}
	diags.AddError("Log archive "+action+" failed", fmt.Sprintf("API returned status %d: %s", status, body))
}
