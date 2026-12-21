variable "github_pat" {
  type      = string
  sensitive = true
}

resource "archestra_github_pat" "example" {
  name  = "existing-source-token"
  token = var.github_pat
}

# The token read from Google Secret Manager at apply and kept out of plan and
# state. Bump token_wo_version to send a new token.
ephemeral "google_secret_manager_secret_version" "github_pat" {
  secret = "github-pat"
}

resource "archestra_github_pat" "write_only" {
  name             = "release-token"
  token_wo         = ephemeral.google_secret_manager_secret_version.github_pat.secret_data
  token_wo_version = "1"
}
