variable "teams_app_secret" {
  type      = string
  sensitive = true
}

resource "archestra_chatops_ms_teams" "this" {
  app_id     = "00000000-0000-0000-0000-000000000000"
  tenant_id  = "11111111-1111-1111-1111-111111111111"
  app_secret = var.teams_app_secret
}

# Or read the secret from Google Secret Manager at apply and keep it out of
# plan and state. Bump app_secret_wo_version to send a new secret.
#
# ephemeral "google_secret_manager_secret_version" "teams_app_secret" {
#   secret = "teams-app-secret"
# }
#
# resource "archestra_chatops_ms_teams" "this" {
#   app_id                = "00000000-0000-0000-0000-000000000000"
#   tenant_id             = "11111111-1111-1111-1111-111111111111"
#   app_secret_wo         = ephemeral.google_secret_manager_secret_version.teams_app_secret.secret_data
#   app_secret_wo_version = "1"
# }
