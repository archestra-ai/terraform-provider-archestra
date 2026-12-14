# The platform makes built-in agents; this resource adopts one and sets the
# model it runs on. Find the identifiers with the archestra_agent data source
# (built_in_agent_config), or in the error an unknown name returns.
data "archestra_model" "haiku" {
  model_id     = "claude-haiku-4-5"
  llm_provider = "anthropic"
}

data "archestra_model_provider" "anthropic" {
  name         = "Anthropic"
  llm_provider = "anthropic"
}

# Chat titles are short, so a small model is enough.
resource "archestra_built_in_agent" "chat_titles" {
  name           = "chat-title-generation-subagent"
  model_id       = data.archestra_model.haiku.id
  llm_api_key_id = data.archestra_model_provider.anthropic.id

  # With the organization's iac_managed_label (archestra_organization_settings),
  # the agent's key and model are read-only in the app.
  labels = [{ key = "managed-by", value = "terraform" }]
}
