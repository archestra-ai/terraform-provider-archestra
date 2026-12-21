variable "slack_bot_token" {
  type      = string
  sensitive = true
}

variable "slack_app_level_token" {
  type      = string
  sensitive = true
}

# The shared bot: each channel or direct message is bound to an agent.
resource "archestra_chatops_slack" "this" {
  connection_mode = "socket"
  app_id          = "A0123456789"
  bot_token       = var.slack_bot_token
  app_level_token = var.slack_app_level_token
}

# Or read the tokens from Google Secret Manager at apply and keep them out of
# plan and state. Bump secrets_wo_version to send new tokens.
#
# ephemeral "google_secret_manager_secret_version" "slack_bot_token" {
#   secret = "slack-bot-token"
# }
#
# ephemeral "google_secret_manager_secret_version" "slack_app_token" {
#   secret = "slack-app-level-token"
# }
#
# resource "archestra_chatops_slack" "this" {
#   connection_mode    = "socket"
#   app_id             = "A0123456789"
#   bot_token_wo       = ephemeral.google_secret_manager_secret_version.slack_bot_token.secret_data
#   app_level_token_wo = ephemeral.google_secret_manager_secret_version.slack_app_token.secret_data
#   secrets_wo_version = "1"
# }
