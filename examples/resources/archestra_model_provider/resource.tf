# --- Variables this file references ---
# Add to your variables.tf (set values via TF_VAR_<name> env vars or a
# gitignored terraform.tfvars):
#
#   variable "openai_api_key"                  { type = string, sensitive = true }
#   variable "anthropic_api_key_engineering"   { type = string, sensitive = true }
#   variable "azure_openai_key"                { type = string, sensitive = true }
#
# Also assumed declared elsewhere in your module: archestra_team.engineering.

# The plaintext key is sent to the backend
# on create and stored encrypted; pass via a TF variable so it never lands
# in version control.
resource "archestra_model_provider" "inline" {
  name         = "Production OpenAI Key"
  api_key      = var.openai_api_key
  llm_provider = "openai"
  is_primary   = true
}

# Additional provider key. Manage object access through direct grants.
resource "archestra_model_provider" "engineering_anthropic" {
  name         = "Engineering Anthropic Key"
  api_key      = var.anthropic_api_key_engineering
  llm_provider = "anthropic"
}

# Self-hosted Ollama via custom base URL.
# `api_key` can be any non-empty string; the backend doesn't use it for
# Ollama, but the wire schema requires the field.
resource "archestra_model_provider" "ollama_local" {
  name         = "Local Ollama"
  api_key      = "unused"
  llm_provider = "ollama"
  base_url     = "http://ollama.internal.acme.com:11434"
}

# Azure OpenAI. Set the deployment endpoint via base_url.
resource "archestra_model_provider" "azure_openai" {
  name         = "Azure OpenAI East-US"
  api_key      = var.azure_openai_key
  llm_provider = "azure"
  base_url     = "https://acme-openai-eastus.openai.azure.com/"
}

# A key read from Google Secret Manager at apply and kept out of plan and
# state. api_key, the AWS keys and extra_headers each have a `_wo` twin; bump
# secrets_wo_version to send new values.
ephemeral "google_secret_manager_secret_version" "openai_key" {
  secret = "openai-api-key"
}

resource "archestra_model_provider" "openai_write_only" {
  name               = "Batch OpenAI Key"
  api_key_wo         = ephemeral.google_secret_manager_secret_version.openai_key.secret_data
  secrets_wo_version = "1"
  llm_provider       = "openai"
}

# Keyless Azure AI Foundry connection that signs in with Microsoft Entra ID
# as its own managed identity. Leave api_key unset; Entra ID sign-in must be
# enabled on the deployment.
resource "archestra_model_provider" "azure_foundry_entra" {
  name         = "Azure AI Foundry (partner tenant)"
  llm_provider = "azure"
  base_url     = "https://partner-foundry.openai.azure.com/openai"

  azure_identity = {
    tenant_id       = "00000000-0000-0000-0000-000000000001"
    client_id       = "00000000-0000-0000-0000-000000000002"
    subscription_id = "00000000-0000-0000-0000-000000000003"
  }
}

# Keyless Gemini connection on Vertex AI that reaches a second Google Cloud
# project through Workload Identity Federation. Leave api_key unset; the
# deployment must run Gemini on Vertex AI.
resource "archestra_model_provider" "gemini_vertex_partner" {
  name         = "Gemini (partner project)"
  llm_provider = "gemini"

  vertex_ai_settings = {
    project                    = "partner-project-123"
    location                   = "europe-west4"
    workload_identity_provider = "//iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/archestra/providers/cluster-oidc"
    service_account            = "vertex@partner-project-123.iam.gserviceaccount.com"
  }
}
