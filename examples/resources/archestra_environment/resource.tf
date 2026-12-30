resource "archestra_environment" "staging" {
  name        = "Staging"
  description = "Staging deployments"

  # A node pool the deployment declares under
  # archestra.orchestrator.kubernetes.nodePlacements in its Helm values. Leave
  # it out to run on the deployment's default nodes.
  node_pool = "untrusted"

  trusted_image_registries = ["ghcr.io/example"]
  labels                   = [{ key = "stage", value = "staging" }]
  network_policy = {
    egress_mode     = "restricted"
    domain_preset   = "common_dependencies"
    allowed_domains = ["api.example.com"]
    allowed_cidrs   = []
  }

  # "use" deploys every kind of object. "read" plus deploy-* actions limits a
  # grant to those kinds.
  permissions = [{
    subject_type = "role"
    subject_id   = "member"
    actions      = ["read", "deploy-agent", "deploy-mcp-gateway"]
  }]
}
