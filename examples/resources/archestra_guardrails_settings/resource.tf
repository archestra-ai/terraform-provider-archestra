data "archestra_model" "haiku" {
  model_id     = "claude-haiku-4-5"
  llm_provider = "anthropic"
}

data "archestra_model_provider" "anthropic" {
  name         = "Anthropic"
  llm_provider = "anthropic"
}

# The annotator reads every tool call the guardrails policy sends to it, so a
# small, fast model keeps its cost and latency down.
resource "archestra_guardrails_settings" "this" {
  annotator_model_id       = data.archestra_model.haiku.id
  annotator_llm_api_key_id = data.archestra_model_provider.anthropic.id
}
