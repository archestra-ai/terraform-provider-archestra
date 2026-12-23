variable "support_bot_token" {
  type      = string
  sensitive = true
}

variable "support_app_level_token" {
  type      = string
  sensitive = true
}

data "archestra_agent" "support" {
  name = "Support"
}

# A second Slack app whose bot always answers as the Support agent.
resource "archestra_chatops_slack_agent_bot" "support" {
  agent_id        = data.archestra_agent.support.id
  connection_mode = "socket"
  app_id          = "A0987654321"
  bot_token       = var.support_bot_token
  app_level_token = var.support_app_level_token

  # With the organization's iac_managed_label (archestra_organization_settings),
  # this makes the bot read-only in the app.
  labels = [{ key = "managed-by", value = "terraform" }]
}

# The same bot with its tokens read from Google Secret Manager at apply and
# kept out of plan and state. Bump secrets_wo_version to send new tokens.
ephemeral "google_secret_manager_secret_version" "release_bot_token" {
  secret = "release-bot-slack-bot-token"
}

ephemeral "google_secret_manager_secret_version" "release_app_token" {
  secret = "release-bot-slack-app-token"
}

data "archestra_agent" "release" {
  name = "Release"
}

resource "archestra_chatops_slack_agent_bot" "release" {
  agent_id           = data.archestra_agent.release.id
  connection_mode    = "socket"
  app_id             = "A0123456789"
  bot_token_wo       = ephemeral.google_secret_manager_secret_version.release_bot_token.secret_data
  app_level_token_wo = ephemeral.google_secret_manager_secret_version.release_app_token.secret_data
  secrets_wo_version = "1"
}
