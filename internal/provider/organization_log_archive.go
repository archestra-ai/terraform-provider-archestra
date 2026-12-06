package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// The log archive lives behind its own endpoint (/api/organization/log-archive),
// not on the organization. Like the defaults, it is unmanaged until
// configured, so older releases and readers without access work as before.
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
	// The generated response parser rejects the plain 404 that releases
	// without the endpoint return, so only the 200 body is decoded.
	status, body, err := chatOpsRaw(r.client.GetLogArchive(ctx))
	if err != nil {
		diags.AddError("Log archive read failed", err.Error())
		return
	}
	if (status == http.StatusForbidden || status == http.StatusNotFound) && !managed {
		data.LogArchiveBlobProviderID = types.StringNull()
		return
	}
	if status != http.StatusOK {
		logArchiveStatusError("read", status, body, diags)
		return
	}
	var archive client.LogArchiveStatus
	if err := json.Unmarshal(body, &archive); err != nil {
		diags.AddError("Invalid log archive response", err.Error())
		return
	}
	data.LogArchiveBlobProviderID = logArchiveStateValue(managed, archive.BlobProviderId)
}

// logArchiveStateValue maps the picked provider to state. None picked reads as
// "" when the attribute is managed, so a provider cleared in the app shows up
// as a diff against a configured UUID.
func logArchiveStateValue(managed bool, picked *uuid.UUID) types.String {
	if picked != nil {
		return types.StringValue(picked.String())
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
	body, ok := logArchiveRequest(id, diags)
	if !ok {
		return
	}
	status, response, err := chatOpsRaw(r.client.UpdateLogArchive(ctx, body))
	if err != nil {
		diags.AddError("Log archive update failed", err.Error())
		return
	}
	if status != http.StatusOK {
		logArchiveStatusError("update", status, response, diags)
	}
}

// logArchiveRequest turns "" into null, which stops archiving.
func logArchiveRequest(id string, diags *diag.Diagnostics) (client.UpdateLogArchiveJSONRequestBody, bool) {
	if id == "" {
		return client.UpdateLogArchiveJSONRequestBody{}, true
	}
	parsed, ok := parseUUID(id, diags)
	if !ok {
		return client.UpdateLogArchiveJSONRequestBody{}, false
	}
	return client.UpdateLogArchiveJSONRequestBody{BlobProviderId: &parsed}, true
}

func logArchiveStatusError(action string, status int, body []byte, diags *diag.Diagnostics) {
	if status == 404 {
		diags.AddError("Log archive unavailable", "This Archestra release has no log archive; log_archive_blob_provider_id needs 1.5.0-rc.51 or later. "+string(body))
		return
	}
	diags.AddError("Log archive "+action+" failed", fmt.Sprintf("API returned status %d: %s", status, body))
}
