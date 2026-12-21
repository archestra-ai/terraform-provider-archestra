variable "telegram_bot_token" {
  type      = string
  sensitive = true
}

resource "archestra_chatops_telegram" "this" {
  bot_token = var.telegram_bot_token
}

# Or read the token from Google Secret Manager at apply and keep it out of
# plan and state. Bump bot_token_wo_version to send a new token.
#
# ephemeral "google_secret_manager_secret_version" "telegram_bot_token" {
#   secret = "telegram-bot-token"
# }
#
# resource "archestra_chatops_telegram" "this" {
#   bot_token_wo         = ephemeral.google_secret_manager_secret_version.telegram_bot_token.secret_data
#   bot_token_wo_version = "1"
# }
