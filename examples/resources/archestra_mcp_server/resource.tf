# Variables (declare in your variables.tf): github_pat (string, sensitive).
# Externals (declare elsewhere): archestra_team.engineering, archestra_agent.support.
#
# Bare-apply caveats: the GitHub install spawns `npx @modelcontextprotocol/server-github`
# which calls GitHub's API and needs a real PAT for tool discovery.

# Step 1: register the MCP server in the private catalog. The catalog item
# captures *how* to run the server; the install captures *that* it runs.
resource "archestra_mcp_registry_entry" "filesystem" {
  name        = "filesystem"
  description = "Read-only filesystem MCP server"
  docs_url    = "https://github.com/modelcontextprotocol/servers/tree/main/src/filesystem"

  local_config = {
    command   = "npx"
    arguments = ["-y", "@modelcontextprotocol/server-filesystem", "/tmp"]

    environment = [
      { key = "NODE_ENV", type = "plain_text", value = "production" },
    ]
  }
}

# Step 2: install it. Tools are discovered asynchronously; once the install
# settles, `tool_id_by_name` is populated for one-line lookups elsewhere.
resource "archestra_mcp_server" "filesystem" {
  name       = "filesystem"
  catalog_id = archestra_mcp_registry_entry.filesystem.id
}

# Install with auth fields supplied — the catalog item declared `auth_fields`
# so the install must pass values via `access_token` (or environment values).
resource "archestra_mcp_registry_entry" "github" {
  name             = "github"
  description      = "GitHub MCP server"
  auth_description = "Requires a GitHub PAT"

  local_config = {
    command   = "npx"
    arguments = ["-y", "@modelcontextprotocol/server-github"]
  }

  auth_fields = [
    {
      name     = "GITHUB_TOKEN"
      label    = "GitHub PAT"
      type     = "password"
      required = true
    }
  ]
}

resource "archestra_mcp_server" "github" {
  name         = "github"
  catalog_id   = archestra_mcp_registry_entry.github.id
  access_token = var.github_pat # Secret — pass via TF_VAR_github_pat or a vault data source.
}

# The same install with the token read from Google Secret Manager at apply and
# kept out of plan and state. Bump access_token_wo_version to reinstall with a
# new token.
ephemeral "google_secret_manager_secret_version" "github_pat" {
  secret = "github-pat"
}

resource "archestra_mcp_server" "github_write_only" {
  name                    = "github-wo"
  catalog_id              = archestra_mcp_registry_entry.github.id
  access_token_wo         = ephemeral.google_secret_manager_secret_version.github_pat.secret_data
  access_token_wo_version = "1"
}

# Catalog item that exposes `user_config` so installs can pass per-team
# values. The map keys here are the field names the installer must
# supply via `user_config_values` on the install below.
resource "archestra_mcp_registry_entry" "with_user_config" {
  name        = "configurable-fs"
  description = "Filesystem MCP server with installer-supplied workspace + tuning"

  local_config = {
    command   = "npx"
    arguments = ["-y", "@modelcontextprotocol/server-filesystem"]
  }

  user_config = {
    workspace = {
      title       = "Workspace path"
      description = "Absolute path the server is allowed to read."
      type        = "string"
      required    = true
    }
    max_results = {
      title       = "Max results"
      description = "Cap on results returned per call."
      type        = "number"
      default     = jsonencode(50)
    }
    enable_cache = {
      title       = "Enable cache"
      description = "Whether to cache directory listings between calls."
      type        = "boolean"
      default     = jsonencode(true)
    }
  }
}

# Team-scoped install (scope = "team" with the team) + per-install
# user_config_values for catalog items that expose `user_config`. Values reach
# the server as text: strings go in as they are, other types through jsonencode.
resource "archestra_mcp_server" "filesystem_team" {
  name       = "filesystem-eng"
  catalog_id = archestra_mcp_registry_entry.with_user_config.id
  scope      = "team"
  team_id    = archestra_team.engineering.id

  user_config_values = {
    workspace    = "/home/eng"
    max_results  = jsonencode(100)
    enable_cache = jsonencode(false)
  }

  # Pre-bind the install to a list of agents so they can see its tools.
  agent_ids = [archestra_agent.support.id]
}

# A secret read from Google Secret Manager at apply and kept out of plan and
# state. Bump environment_values_wo_version to reinstall with a new value.
ephemeral "google_secret_manager_secret_version" "slack_bot_token" {
  secret = "slack-bot-token"
}

resource "archestra_mcp_server" "slack" {
  name       = "slack"
  catalog_id = archestra_mcp_registry_entry.with_user_config.id
  scope      = "org"

  environment_values_wo = {
    SLACK_BOT_TOKEN = ephemeral.google_secret_manager_secret_version.slack_bot_token.secret_data
  }
  environment_values_wo_version = "1"
}
