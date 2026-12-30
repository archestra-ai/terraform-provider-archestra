package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// kubernetesDefaultsMinimumAPIVersion is the first Archestra release with the
// organization's Kubernetes defaults and an agent's own namespace and node pool.
const kubernetesDefaultsMinimumAPIVersion = "1.6.0-rc.11"

// No default of its own (null) reads as "", and "" is sent back as null; a
// response without the setting leaves it null.
func TestOrganizationKubernetesDefaultsMapping(t *testing.T) {
	fields := map[string]func(*OrganizationSettingsResourceModel) types.String{
		"agentRuntimeNamespace":           func(d *OrganizationSettingsResourceModel) types.String { return d.AgentRuntimeNamespace },
		"agentRuntimePlacement":           func(d *OrganizationSettingsResourceModel) types.String { return d.AgentRuntimePlacement },
		"agentRuntimePrivilegedPlacement": func(d *OrganizationSettingsResourceModel) types.String { return d.AgentRuntimePrivilegedPlacement },
		"mcpServerPlacement":              func(d *OrganizationSettingsResourceModel) types.String { return d.McpServerPlacement },
	}
	for field, read := range fields {
		for body, want := range map[string]types.String{
			`{"` + field + `":"pool-a"}`: types.StringValue("pool-a"),
			`{"` + field + `":null}`:     types.StringValue(""),
			`{}`:                         types.StringNull(),
		} {
			var data OrganizationSettingsResourceModel
			var diags diag.Diagnostics
			flattenCurrentOrganizationSettings(&data, []byte(body), &diags)
			if got := read(&data); diags.HasError() || !got.Equal(want) {
				t.Errorf("%s: got %v, want %v, diags %v", body, got, want, diags)
			}
		}
	}
	for _, spec := range currentOrganizationSpecs("workload-placement") {
		if !spec.OmitOnNull || spec.Encoder == nil || spec.Encoder("") != nil || spec.Encoder("pool-a") != "pool-a" {
			t.Errorf(`%s must omit an unset value, send "" as null and keep a name`, spec.TFName)
		}
	}
}

func kubernetesDefaultsPreCheck(t *testing.T) {
	testAccPreCheck(t)
	if !testAccAPIVersionAtLeast(t, kubernetesDefaultsMinimumAPIVersion) {
		t.Skipf("Kubernetes defaults need Archestra %s or later", kubernetesDefaultsMinimumAPIVersion)
	}
}

// The stack declares the tf-acceptance node pool in .github/values-ci.yaml.
// Only the agent run pool is exercised: nothing starts runs on this stack,
// while moving the MCP server pool would restart servers other tests use.
// Ends with "" so the stack is left on the cluster's default scheduling.
func TestAccOrganizationSettingsKubernetesDefaults(t *testing.T) {
	if os.Getenv("TF_ACC") != "" {
		kubernetesDefaultsPreCheck(t)
	}
	const name = "archestra_organization_settings.test"
	const attribute = "agent_runtime_node_pool"
	config := func(value string) string {
		return fmt.Sprintf(`resource "archestra_organization_settings" "test" {
  agent_runtime_node_pool = %q
}`, value)
	}
	update := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)}}
	empty := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}
	resource.Test(t, resource.TestCase{PreCheck: func() { testAccPreCheck(t) }, ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config("tf-acceptance"), Check: resource.TestCheckResourceAttr(name, attribute, "tf-acceptance")},
		{Config: config("tf-acceptance"), ConfigPlanChecks: empty},
		{ResourceName: name, ImportState: true, ImportStateVerify: true},
		{Config: config("tf-undeclared"), ExpectError: regexp.MustCompile(`workload-placement settings`)},
		{Config: config(""), ConfigPlanChecks: update, Check: resource.TestCheckResourceAttr(name, attribute, "")},
		{Config: config(""), ConfigPlanChecks: empty},
	}})
}

func TestAccAgentResource_RuntimePlacement(t *testing.T) {
	const name = "archestra_agent.test"
	config := func(placement string) string {
		return fmt.Sprintf(`resource "archestra_agent" "test" {
  name = "tf-acc-agent-runtime-node-pool"
  %s
}`, placement)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { kubernetesDefaultsPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config(`runtime_node_pool = "tf-acceptance"`), Check: resource.TestCheckResourceAttr(name, "runtime_node_pool", "tf-acceptance")},
			{ResourceName: name, ImportState: true, ImportStateVerify: true},
			{Config: config(`runtime_node_pool = "tf-acceptance"`), PlanOnly: true},
			{Config: config(`runtime_node_pool = "tf-undeclared"`), ExpectError: regexp.MustCompile(`tf-undeclared|node pool`)},
			// Removing the attribute returns the agent to its environment's nodes in place.
			{
				Config:           config(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)}},
				Check:            resource.TestCheckNoResourceAttr(name, "runtime_node_pool"),
			},
			{Config: config(""), PlanOnly: true},
		},
	})
}

// mcp_server_namespace and its earlier name, default_environment_namespace,
// write one field and read back the same value, whichever is configured.
func TestOrganizationMcpServerNamespaceAlias(t *testing.T) {
	organization := map[string]any{
		"id": "org", "name": "Org", "slug": "org", "createdAt": "2026-01-01T00:00:00Z", "customFont": "lato", "theme": "cosmic-night",
		"defaultEnvironmentNamespace": nil,
	}
	var writes []any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch req.Method + " " + req.URL.Path {
		case "GET /health":
			fmt.Fprint(w, `{"version":"1.6.0-rc.11"}`)
			return
		case "GET /api/organization", "PATCH /api/organization/appearance-settings":
		case "PATCH /api/organization/default-environment":
			sent := map[string]any{}
			if err := json.NewDecoder(req.Body).Decode(&sent); err != nil {
				t.Error(err)
			}
			writes = append(writes, sent["namespace"])
			organization["defaultEnvironmentNamespace"] = sent["namespace"]
		default:
			// Settings this configuration leaves unmanaged.
			if req.Method != http.MethodGet {
				t.Errorf("unexpected write %s %s", req.Method, req.URL.Path)
			}
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{}`)
			return
		}
		if err := json.NewEncoder(w).Encode(organization); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()

	const name = "archestra_organization_settings.test"
	config := func(settings string) string {
		return fmt.Sprintf(`provider "archestra" {
  base_url = %q
  api_key  = "fixture-key"
}
resource "archestra_organization_settings" "test" {
  %s
}`, server.URL, settings)
	}
	both := func(want string) resource.TestCheckFunc {
		return resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(name, "mcp_server_namespace", want),
			resource.TestCheckResourceAttr(name, "default_environment_namespace", want),
		)
	}
	// Each apply is followed by a plan that must be empty.
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config(`default_environment_namespace = "tools-a"`), Check: both("tools-a")},
		// Moving to the new name with the same value writes nothing.
		{Config: config(`mcp_server_namespace = "tools-a"`), Check: both("tools-a")},
		{Config: config(`mcp_server_namespace = "tools-b"`), Check: both("tools-b")},
		{Config: config("mcp_server_namespace = \"tools-b\"\n  default_environment_namespace = \"tools-b\""), Check: both("tools-b")},
		{Config: config("mcp_server_namespace = \"tools-b\"\n  default_environment_namespace = \"tools-c\""), ExpectError: regexp.MustCompile(`Conflicting MCP server namespace`)},
		// Left out of the configuration, the value stays as it is.
		{Config: config(""), Check: both("tools-b")},
	}})
	if len(writes) != 2 || writes[0] != "tools-a" || writes[1] != "tools-b" {
		t.Fatalf("namespace writes = %v, want tools-a then tools-b", writes)
	}
}
