package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// Write-only secrets (`<attr>_wo`) are the twins of secret attributes that
// Terraform never keeps in plan or state. Their value is only in the
// configuration, so a stored version attribute (`<attr>_wo_version`, or
// `secrets_wo_version` for a resource with several) tells the provider when to
// send them: on create and whenever the version changes.

// writeOnlyString is the write-only twin of the sibling attribute `stored`
// (empty when there is none), sent with the root attribute `version`.
func writeOnlyString(stored, version, noun, description string) schema.StringAttribute {
	validators := []validator.String{
		stringvalidator.LengthAtLeast(1),
		stringvalidator.AlsoRequires(path.MatchRoot(version)),
	}
	use := ""
	if stored != "" {
		validators = append(validators, stringvalidator.ConflictsWith(path.MatchRelative().AtParent().AtName(stored)))
		use = " Use it in place of `" + stored + "`."
	}
	return schema.StringAttribute{
		Optional:            true,
		Sensitive:           true,
		WriteOnly:           true,
		MarkdownDescription: description + ", never stored in plan or state." + use + " Terraform sends it when the " + noun + " is created and whenever `" + version + "` changes.",
		Validators:          validators,
	}
}

// writeOnlyVersion is the stored attribute that says when to send the
// write-only secrets. `secrets` are the write-only attributes it covers; a
// single one is named in the description. `note` adds what makes it null on
// refresh, if anything.
// With replace, a change replaces the resource, like a change to the stored
// secret does.
func writeOnlyVersion(secrets []path.Expression, noun, note string, replace bool) schema.StringAttribute {
	subject, origin, them := "the current write-only secrets", "the secret versions they came from", "them"
	if len(secrets) == 1 {
		name := "`" + secrets[0].String() + "`"
		subject, origin, them = "the current "+name, "the secret version it came from", name
	}
	description := "Any value that identifies " + subject + ", such as " + origin + ". Terraform sends " + them + " when the " + noun + " is created and whenever this changes."
	if replace {
		description = "Any value that identifies " + subject + ", such as " + origin + ". Changing it replaces the " + noun + " and sends " + them + " again."
	}
	if note != "" {
		description += " " + note
	}
	attr := schema.StringAttribute{
		Optional:            true,
		MarkdownDescription: description,
	}
	if replace {
		attr.PlanModifiers = []planmodifier.String{stringplanmodifier.RequiresReplace()}
	}
	return attr
}

// writeOnlyDue reports whether the write-only secrets must be sent: the
// version is set and the resource is new or the version changed.
func writeOnlyDue(version, prior types.String, creating bool) bool {
	if version.IsNull() || version.IsUnknown() {
		return false
	}
	return creating || !version.Equal(prior)
}

// writeOnlyDueRaw is writeOnlyDue for resources that work on raw plan and
// prior values. A null prior is a create.
func writeOnlyDueRaw(ctx context.Context, s tfsdk.State, plan, prior tftypes.Value, version path.Path, diags *diag.Diagnostics) bool {
	var planned, previous types.String
	diags.Append(tfsdk.State{Schema: s.Schema, Raw: plan}.GetAttribute(ctx, version, &planned)...)
	if !prior.IsNull() {
		diags.Append(tfsdk.State{Schema: s.Schema, Raw: prior}.GetAttribute(ctx, version, &previous)...)
	}
	if diags.HasError() {
		return false
	}
	return writeOnlyDue(planned, previous, prior.IsNull())
}

// configString reads a write-only string from the configuration. It reports
// false when the value is null or unknown.
func configString(ctx context.Context, config tfsdk.Config, at path.Path, diags *diag.Diagnostics) (string, bool) {
	// Read it as a raw value so custom string types, such as normalized JSON,
	// convert too.
	var raw attr.Value
	diags.Append(config.GetAttribute(ctx, at, &raw)...)
	str, ok := raw.(basetypes.StringValuable)
	if !ok || raw.IsNull() || raw.IsUnknown() {
		return "", false
	}
	value, d := str.ToStringValue(ctx)
	diags.Append(d...)
	return value.ValueString(), !d.HasError()
}

// writeOnlySentKey is the private state key listing the write-only secrets
// last sent, so a refresh can tell whether the backend still holds them.
const writeOnlySentKey = "write_only_sent"

type privateState interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
	SetKey(ctx context.Context, key string, value []byte) diag.Diagnostics
}

func setWriteOnlySent(ctx context.Context, private privateState, sent []string, diags *diag.Diagnostics) {
	if len(sent) == 0 {
		if previous, _ := private.GetKey(ctx, writeOnlySentKey); len(previous) > 0 {
			diags.Append(private.SetKey(ctx, writeOnlySentKey, nil)...)
		}
		return
	}
	encoded, err := json.Marshal(sent)
	if err != nil {
		diags.AddError("Private State Encoding Failed", err.Error())
		return
	}
	diags.Append(private.SetKey(ctx, writeOnlySentKey, encoded)...)
}

func writeOnlySent(ctx context.Context, private privateState, diags *diag.Diagnostics) []string {
	raw, d := private.GetKey(ctx, writeOnlySentKey)
	diags.Append(d...)
	var sent []string
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &sent)
	}
	return sent
}
