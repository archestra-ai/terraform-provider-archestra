# Custom RBAC role (Enterprise Edition only). Assign it to users
# through the platform UI or via your IdP's group mapping.
#
# Actions are validated against the current backend resource/action matrix. Predefined roles (admin, member,
# owner, etc.) are managed by the backend and cannot be modified
# through this resource.
#
# Backend limitation: `description` cannot be cleared once set. The
# wire schema is non-nullable, and an empty string is silently dropped
# server-side. To remove a description, delete and recreate the role.
# Removing the attribute from HCL leaves the existing backend value
# untouched (merge-patch omits null transitions for this field).

resource "archestra_role" "support_reader" {
  name        = "Support Reader"
  description = "Read-only access to support agents and their MCP gateways."

  permission = {
    agent                 = ["read"]
    mcpServerInstallation = ["read"]
    mcpGateway            = ["read"]
  }

  # With the organization's iac_managed_label (archestra_organization_settings),
  # this makes the role read-only in the app. It can still be assigned.
  labels = [{ key = "managed-by", value = "terraform" }]
}

resource "archestra_role" "team_lead" {
  name        = "Team Lead"
  description = "Manage team membership and the team's agents."

  permission = {
    agent  = ["read", "create", "delete"]
    team   = ["read", "update"]
    apiKey = ["read", "create"]
  }
}
