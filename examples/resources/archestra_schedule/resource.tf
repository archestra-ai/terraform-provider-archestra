# Run an agent on a cron schedule.
#
# `cron_expression` and `timezone` are validated by the backend; invalid
# values are rejected at apply time. Only internal agents
# (`agent_type = "agent"`) accept triggers — gateways and proxies
# return 400.

resource "archestra_schedule" "daily_summary" {
  name             = "Daily Engineering Summary"
  agent_id         = archestra_agent.support.id
  project_id       = archestra_project.reports.id
  message_template = "Summarise the last 24 hours of GitHub issues into a Slack-ready digest."
  cron_expression  = "0 9 * * 1-5"
  timezone         = "America/New_York"

  # With the organization's iac_managed_label (archestra_organization_settings),
  # this makes the schedule read-only in the app. Anyone can still run it now.
  labels = [{ key = "managed-by", value = "terraform" }]
}

# Paused trigger — set `enabled = false` instead of deleting so you
# can resume by flipping it back to true without losing the config.
resource "archestra_schedule" "incident_drill" {
  name             = "Quarterly Incident Drill"
  agent_id         = archestra_agent.support.id
  project_id       = archestra_project.reports.id
  message_template = "Simulate an SEV-1 customer outage; walk through the runbook end-to-end."
  cron_expression  = "0 14 1 */3 *"
  timezone         = "UTC"
  enabled          = false
}

# Without `project_id`, the platform creates a private project named after
# the schedule, owned by the identity that applies, and `project_id` reads
# its ID back.
resource "archestra_schedule" "nightly_sweep" {
  name             = "Nightly sweep"
  agent_id         = archestra_agent.support.id
  message_template = "Run the nightly sweep."
  cron_expression  = "0 3 * * *"
  timezone         = "UTC"
}

# Without `name`, the platform names the schedule after its agent, numbered
# when the project already holds that name. `name` then reads it back.
resource "archestra_schedule" "weekly_digest" {
  agent_id         = archestra_agent.support.id
  project_id       = archestra_project.reports.id
  message_template = "Summarise this week's merged pull requests."
  cron_expression  = "0 16 * * 5"
  timezone         = "UTC"
}

# A service account runs this one: its runs act with the account's access, not
# the applying identity's. A schedule never changes who it runs as, so
# changing `service_account_id` replaces it.
resource "archestra_schedule" "nightly_triage" {
  name               = "Nightly triage"
  agent_id           = archestra_agent.support.id
  project_id         = archestra_project.reports.id
  service_account_id = archestra_service_account.triage.id
  message_template   = "Triage the issues opened today."
  cron_expression    = "0 2 * * *"
  timezone           = "UTC"
}
