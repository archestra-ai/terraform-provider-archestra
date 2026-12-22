# Start an agent run for each new Sentry issue.
#
# Paste `url` into the Sentry integration's webhook URL. The signing secret
# is the integration's client secret; it never enters plan or state.

ephemeral "google_secret_manager_secret_version" "sentry_client_secret" {
  secret = "sentry-integration-client-secret"
}

resource "archestra_webhook_trigger" "sentry_errors" {
  name              = "Sentry production errors"
  agent_id          = archestra_agent.triage.id
  signature_scheme  = "sentry"
  secret_wo         = ephemeral.google_secret_manager_secret_version.sentry_client_secret.secret_data
  secret_wo_version = "1"

  instructions = "Investigate this Sentry issue and open a fix if the cause is clear."
  fields = {
    issue_url = "/data/issue/web_url"
    title     = "/data/issue/title"
    project   = "/data/issue/project/slug"
  }
  filters = {
    "/action" = ["created"]
  }
}

# Grafana alerts carry no delivery ID: drop repeats of the same alert for an
# hour, and run at most once every 30 minutes per alerting agent.
resource "archestra_webhook_trigger" "runtime_alerts" {
  name              = "Runtime alerts"
  agent_id          = archestra_agent.triage.id
  signature_scheme  = "grafana"
  secret_wo         = var.grafana_webhook_secret
  secret_wo_version = "1"

  instructions = "Diagnose this runtime alert."
  fields = {
    alert    = "/commonLabels/alertname"
    agent_id = "/commonLabels/agent_id"
  }
  filters = {
    "/status" = ["firing"]
  }
  dedup_window_seconds = 3600
  group_fields         = ["agent_id"]
  cooldown_seconds     = 1800
}

output "sentry_webhook_url" {
  value = archestra_webhook_trigger.sentry_errors.url
}
