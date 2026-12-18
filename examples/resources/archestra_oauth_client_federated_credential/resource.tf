# Let a GitHub Actions workflow on `main` sign in as an OAuth client with the
# job's own OIDC token, sent as the client assertion of a client credentials
# grant, so the repository stores no client secret.
#
# Every value matches exactly; there are no wildcards. To trust a second
# branch, workflow or environment, declare a second credential (a client
# holds up to 20). Only a client with grant_type "client_credentials" can
# have federated credentials.
resource "archestra_oauth_client" "deployer" {
  name                     = "Deployment automation"
  scopes                   = ["llm:proxy"]
  grant_type               = "client_credentials"
  include_future_providers = true
}

resource "archestra_oauth_client_federated_credential" "example" {
  oauth_client_id = archestra_oauth_client.deployer.id
  name            = "acme/infra deploy workflow on main"
  issuer          = "https://token.actions.githubusercontent.com"
  # The job requests its token with this audience, usually the Archestra URL.
  audience = "https://archestra.example.com"
  subject  = "repo:acme/infra:ref:refs/heads/main"

  # Optional: other claims the token must carry. Pin the workflow file and
  # the repository's immutable ID, so a renamed or recreated repository of
  # the same name is not trusted.
  claim_conditions = {
    job_workflow_ref = "acme/infra/.github/workflows/deploy.yml@refs/heads/main"
    repository_id    = "123456789"
  }
}

# Let any agent that a workload identity provider vouches for with a Workload
# Authorization Grant sign in, for an MCP gateway, as this client. Claim
# conditions pick which grants the credential takes; two such credentials on
# one provider must differ in a claim's value.
resource "archestra_workload_identity_provider" "agents" {
  name       = "Agent platform"
  issuer     = "https://agents.example.com"
  key_source = "issuer_metadata"
}

resource "archestra_oauth_client_federated_credential" "agents" {
  oauth_client_id = archestra_oauth_client.deployer.id
  name            = "Agents of the platform team"
  provider_id     = archestra_workload_identity_provider.agents.id
  admits          = "any_agent"

  claim_conditions = {
    team = "platform"
  }
}
