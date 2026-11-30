package provider

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"

	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// The tiers are organization-wide; the test keeps the default names and sizes,
// so other tests on the same stack see S, M and L throughout. Destroy leaves
// XL behind.
func TestAccAgentRuntimeTiersResource(t *testing.T) {
	if os.Getenv("TF_ACC") != "" && !testAccAPIVersionAtLeast(t, "1.5.0-rc.22") {
		t.Skip("Agent Runtime tier memory needs API 1.5.0-rc.22 or later")
	}
	const name = "archestra_agent_runtime_tiers.test"
	config := func(xl string) string {
		return fmt.Sprintf(`resource "archestra_agent_runtime_tiers" "test" {
  default_tier = "M"
  tiers = [
    { name = "S", cpu_request = 2, pooled = true },
    { name = "M", cpu_request = 4, pooled = true },
    { name = "L", cpu_request = 8 },
    %s
  ]
}`, xl)
	}
	first := `{ name = "XL", cpu_request = 16, cpu_limit = 32, workspace_gib = 40 }`
	second := `{ name = "XL", cpu_request = 16, memory_request_mib = 65536, memory_limit_mib = 131072 }`
	resource.Test(t, resource.TestCase{PreCheck: func() { testAccPreCheck(t) }, ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config(first), Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(name, "default_tier", "M"),
			resource.TestCheckResourceAttr(name, "tiers.#", "4"),
			resource.TestCheckResourceAttr(name, "tiers.0.name", "S"),
			resource.TestCheckResourceAttr(name, "tiers.0.pooled", "true"),
			resource.TestCheckResourceAttr(name, "tiers.2.pooled", "false"),
			resource.TestCheckResourceAttr(name, "tiers.2.warm_spares", "0"),
			resource.TestCheckResourceAttr(name, "tiers.3.name", "XL"),
			resource.TestCheckResourceAttr(name, "tiers.3.workspace_gib", "40"),
			resource.TestCheckNoResourceAttr(name, "tiers.3.memory_request_mib"),
			resource.TestCheckResourceAttrSet(name, "tiers.3.effective_memory_request_mib"),
		)},
		{Config: config(first), ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}},
		{ResourceName: name, ImportState: true, ImportStateVerify: true},
		{Config: config(second), ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)}}, Check: resource.ComposeTestCheckFunc(
			resource.TestCheckNoResourceAttr(name, "tiers.3.cpu_limit"),
			resource.TestCheckNoResourceAttr(name, "tiers.3.workspace_gib"),
			resource.TestCheckResourceAttr(name, "tiers.3.memory_request_mib", "65536"),
			resource.TestCheckResourceAttr(name, "tiers.3.effective_memory_limit_mib", "131072"),
		)},
		{Config: config(second), ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}},
	}})
}

func TestAgentRuntimeTiersLifecycle(t *testing.T) {
	const orgID = "44444444-4444-4444-8444-444444444444"
	// The API returns tiers smallest first, with derived memory and explicit overrides.
	resolved := `{"defaultTier":"small","defaultWorkspaceGiB":20,"tiers":[
		{"name":"small","cpuRequest":2,"cpuLimit":null,"warmSpares":1,"pooled":true,"memoryRequestMiB":4096,"memoryLimitMiB":8192,"workspaceGiB":null},
		{"name":"large","cpuRequest":3,"cpuLimit":null,"warmSpares":0,"pooled":false,"memoryRequestMiB":12288,"memoryLimitMiB":24576,"memoryRequestMiBOverride":12288,"memoryLimitMiBOverride":24576,"workspaceGiB":30}]}`
	var bodies []string
	api := rc41Client(t, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.URL.Path == "/api/organization/agent-settings" && req.Method == http.MethodPatch:
			body, _ := io.ReadAll(req.Body)
			bodies = append(bodies, string(body))
			// The organization holds the tiers as stored, not the ones in effect.
			_, _ = io.WriteString(w, `{"id":"`+orgID+`","agentRuntimeTiers":{"tiers":[]}}`)
		case req.URL.Path == "/api/organization/agent-runtime-tiers" && req.Method == http.MethodGet:
			_, _ = io.WriteString(w, resolved)
		default:
			t.Errorf("unexpected %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	r := &AgentRuntimeTiersResource{client: api}
	plan := rc41State(t, r, `{"default_tier":"small","tiers":[{"name":"large","cpu_request":3,"memory_request_mib":12288,"memory_limit_mib":24576,"pooled":false,"workspace_gib":30},{"name":"small","cpu_request":2,"pooled":true}]}`)
	var created fwresource.CreateResponse
	created.State = plan
	r.Create(t.Context(), fwresource.CreateRequest{Plan: tfsdk.Plan(plan)}, &created)
	if created.Diagnostics.HasError() {
		t.Fatal(created.Diagnostics)
	}
	// Unset values are sent as null: an omitted one keeps what the tier had.
	want := `{"agentRuntimeTiers":{"tiers":[{"cpuLimit":null,"cpuRequest":3,"memoryLimitMiB":24576,"memoryRequestMiB":12288,"name":"large","pooled":false,"workspaceGiB":30},{"cpuLimit":null,"cpuRequest":2,"memoryLimitMiB":null,"memoryRequestMiB":null,"name":"small","pooled":true,"workspaceGiB":null}],"defaultTier":"small"}}`
	if len(bodies) != 1 || bodies[0] != want {
		t.Fatalf("request body = %v, want %s", bodies, want)
	}
	var model AgentRuntimeTiersResourceModel
	created.Diagnostics.Append(created.State.Get(t.Context(), &model)...)
	var tiers []agentRuntimeTierModel
	created.Diagnostics.Append(model.Tiers.ElementsAs(t.Context(), &tiers, false)...)
	if created.Diagnostics.HasError() {
		t.Fatal(created.Diagnostics)
	}
	if model.ID.ValueString() != orgID || model.DefaultTier.ValueString() != "small" || len(tiers) != 2 || tiers[0].Name.ValueString() != "large" {
		t.Fatalf("configured order or identity lost: %v %v %v", model.ID, model.DefaultTier, tiers)
	}
	if tiers[0].MemoryRequestMiB.ValueInt64() != 12288 || tiers[0].MemoryLimitMiB.ValueInt64() != 24576 || tiers[0].WorkspaceGiB.ValueInt64() != 30 || tiers[0].Pooled.ValueBool() || tiers[0].WarmSpares.ValueInt64() != 0 {
		t.Errorf("large tier = %+v", tiers[0])
	}
	if !tiers[1].CPULimit.IsNull() || !tiers[1].MemoryRequestMiB.IsNull() || !tiers[1].WorkspaceGiB.IsNull() || tiers[1].EffectiveMemoryRequestMiB.ValueInt64() != 4096 || !tiers[1].Pooled.ValueBool() || tiers[1].WarmSpares.ValueInt64() != 1 {
		t.Errorf("small tier = %+v", tiers[1])
	}
	var read fwresource.ReadResponse
	read.State = created.State
	r.Read(t.Context(), fwresource.ReadRequest{State: created.State}, &read)
	if read.Diagnostics.HasError() || !read.State.Raw.Equal(created.State.Raw) {
		t.Fatalf("refresh changed state: %v", read.Diagnostics)
	}
	var deleted fwresource.DeleteResponse
	r.Delete(t.Context(), fwresource.DeleteRequest{State: read.State}, &deleted)
	if deleted.Diagnostics.HasError() || deleted.Diagnostics.WarningsCount() != 1 || len(bodies) != 1 {
		t.Fatalf("destroy changed the tiers: %v %v", bodies, deleted.Diagnostics)
	}
}
