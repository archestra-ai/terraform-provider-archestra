package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestPluginFlattenEnabledWithoutAPISwitch(t *testing.T) {
	without := []byte(`{"id":"p1","displayName":"x","description":"","clientType":"claude-code","supportedPlatforms":["posix"],"sourceKind":"manual","files":[],"labels":[],"teams":[],"users":[],"createdBy":null}`)
	with := []byte(`{"id":"p1","displayName":"x","description":"","clientType":"claude-code","supportedPlatforms":["posix"],"sourceKind":"manual","enabled":false,"files":[],"labels":[],"teams":[],"users":[],"createdBy":null}`)
	r := &PluginResource{}
	for _, tc := range []struct {
		name  string
		body  []byte
		prior types.Bool
		want  types.Bool
	}{
		{"configured value kept when the API omits it", without, types.BoolValue(false), types.BoolValue(false)},
		{"unknown resolves to null when the API omits it", without, types.BoolUnknown(), types.BoolNull()},
		{"API value wins when reported", with, types.BoolValue(true), types.BoolValue(false)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var diags diag.Diagnostics
			data := PluginResourceModel{Enabled: tc.prior}
			r.flatten(context.Background(), &data, tc.body, &diags)
			if diags.HasError() {
				t.Fatalf("flatten: %v", diags)
			}
			if !data.Enabled.Equal(tc.want) {
				t.Fatalf("enabled = %s, want %s", data.Enabled, tc.want)
			}
		})
	}
	if pluginReportsEnabled(without) || !pluginReportsEnabled(with) {
		t.Fatal("pluginReportsEnabled misreads the response")
	}
}
