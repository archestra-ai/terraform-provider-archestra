# Start an agent run for each issue another app reports.
#
# Paste `url` into the app's webhook settings. The signing secret is the one
# the app signs with; it never enters plan or state.

ephemeral "google_secret_manager_secret_version" "issues_signing_secret" {
  secret = "issues-webhook-signing-secret"
}

resource "archestra_webhook_trigger" "issues" {
  name              = "New issues"
  agent_id          = archestra_agent.triage.id
  signature_scheme  = "standard_webhooks"
  secret_wo         = ephemeral.google_secret_manager_secret_version.issues_signing_secret.secret_data
  secret_wo_version = "1"

  instructions = "Investigate this issue and open a fix if the cause is clear."
  fields = {
    issue_url = "/data/issue/url"
    title     = "/data/issue/title"
  }
  filters = {
    "/action" = ["created"]
  }
}

# An app that signs with a plain HMAC-SHA256: name the headers it sends. This
# one sends no delivery ID, so drop repeats of the same alert for an hour, and
# run at most once every 30 minutes per alerting service.
resource "archestra_webhook_trigger" "alerts" {
  name             = "Alerts"
  agent_id         = archestra_agent.triage.id
  signature_scheme = "hmac_sha256"
  hmac = {
    signature_header = "x-signature"
    signature_prefix = "sha256="
    timestamp_header = "x-timestamp"
  }
  secret_wo         = var.alerts_signing_secret
  secret_wo_version = "1"

  instructions = "Diagnose this alert."
  fields = {
    alert   = "/labels/alertname"
    service = "/labels/service"
  }
  filters = {
    "/status" = ["firing"]
  }
  dedup_window_seconds = 3600
  group_fields         = ["service"]
  cooldown_seconds     = 1800
}

output "issues_webhook_url" {
  value = archestra_webhook_trigger.issues.url
}
