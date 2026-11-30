# The CPU and memory tiers that Agent Runtime agents choose from with
# `runtime.tier` and `runtime.max_tier`. This resource owns the whole list:
# tiers left out are removed, which fails while an agent still names one.
#
# Memory left unset is derived from the CPU request, and a tier that sets no
# workspace size gets the deployment's default. A pooled tier keeps spare
# containers ready, each holding the tier's full CPU and memory request.
# Destroying the resource leaves the tiers as they are.
resource "archestra_agent_runtime_tiers" "this" {
  default_tier = "M"
  tiers = [
    { name = "S", cpu_request = 2, pooled = true },
    { name = "M", cpu_request = 4, pooled = true },
    { name = "L", cpu_request = 4, memory_request_mib = 16384, memory_limit_mib = 32768, workspace_gib = 50 },
  ]
}
