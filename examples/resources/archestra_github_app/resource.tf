variable "github_app_private_key" {
  type      = string
  sensitive = true
}

resource "archestra_github_app" "example" {
  name            = "existing-source-app"
  app_id          = "12345"
  installation_id = "67890"
  private_key     = var.github_app_private_key
}

# The private key read from Google Secret Manager at apply and kept out of
# plan and state. Bump private_key_wo_version to send a new key.
ephemeral "google_secret_manager_secret_version" "github_app_private_key" {
  secret = "github-app-private-key"
}

resource "archestra_github_app" "write_only" {
  name                   = "release-app"
  app_id                 = "23456"
  installation_id        = "78901"
  private_key_wo         = ephemeral.google_secret_manager_secret_version.github_app_private_key.secret_data
  private_key_wo_version = "1"
}
