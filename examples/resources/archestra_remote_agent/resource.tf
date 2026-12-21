resource "archestra_remote_agent" "external" {
  name    = "external-agent"
  enabled = false
  source = jsonencode({
    type = "inline_card"
    agentCard = {
      name        = "External agent"
      description = "Existing external A2A service."
      version     = "1.0.0"
      supportedInterfaces = [{
        url             = "https://a2a.example.invalid/agent"
        protocolBinding = "JSONRPC"
        protocolVersion = "1.0"
      }]
      capabilities         = { streaming = false }
      defaultInputModes    = ["text/plain"]
      defaultOutputModes   = ["text/plain"]
      skills               = []
      securitySchemes      = {}
      securityRequirements = []
    }
  })
  auth = jsonencode({ type = "none" })
}

# Bearer auth read from Google Secret Manager at apply and kept out of plan
# and state. Bump auth_wo_version to send a new token.
ephemeral "google_secret_manager_secret_version" "partner_agent_token" {
  secret = "partner-agent-token"
}

resource "archestra_remote_agent" "partner" {
  name    = "partner-agent"
  enabled = false
  source = jsonencode({
    type = "inline_card"
    agentCard = {
      name        = "Partner agent"
      description = "Partner A2A service."
      version     = "1.0.0"
      supportedInterfaces = [{
        url             = "https://a2a.partner.example.invalid/agent"
        protocolBinding = "JSONRPC"
        protocolVersion = "1.0"
      }]
      capabilities         = { streaming = false }
      defaultInputModes    = ["text/plain"]
      defaultOutputModes   = ["text/plain"]
      skills               = []
      securitySchemes      = {}
      securityRequirements = []
    }
  })
  auth_wo = jsonencode({
    type       = "bearer"
    credential = ephemeral.google_secret_manager_secret_version.partner_agent_token.secret_data
  })
  auth_wo_version = "1"
}
