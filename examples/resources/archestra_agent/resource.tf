# Externals (declare elsewhere): archestra_team.engineering, archestra_model_provider.vault_backed, archestra_model.claude_sonnet, archestra_credential.github.

# NOTE: `llm_model` is the model name you'd pass to the upstream LLM API
# (e.g. "gpt-4o" for OpenAI, "claude-sonnet-4-5" for Anthropic). The
# platform auto-discovers models from your `archestra_model_provider`,
# so the corresponding key resource must exist for the chosen provider.
# When an agent pins a provider key with `llm_api_key_id`, pair it with
# `model_id`, the id of an `archestra_model` row, as `engineering_qa` does.

# Customer-support agent — the most common shape: a system prompt, an LLM,
# a couple of suggested prompts, and a few labels for filtering in the UI.
resource "archestra_agent" "support" {
  name          = "customer-support"
  description   = "Tier-1 customer support agent"
  icon          = "headphones"
  system_prompt = "You are a friendly customer-support agent. Be concise."
  llm_model     = "gpt-4o"

  # These settings belong to the agent. Omit a collection to preserve it;
  # declare an explicit empty collection to clear it.
  subagent_ids           = [archestra_agent.engineering_qa.id]
  remote_agent_ids       = []
  excluded_subagent_ids  = []
  tools                  = []
  excluded_tool_ids      = []
  excluded_connector_ids = []

  # Keep the manual subagents behind search_tools/run_tool instead of listing
  # each one as its own tool.
  progressive_subagent_loading = true

  skills = {
    mode     = "manual"
    allowed  = []
    excluded = []
  }

  hooks = [{
    event        = "pre_tool_use"
    file_name    = "validate.py"
    content      = "print('Validate tool input before use')"
    requirements = []
    enabled      = true
  }]


  suggested_prompts = [
    {
      summary_title = "Refund a charge"
      prompt        = "Help me refund a customer charge."
    },
    {
      summary_title = "Look up an order"
      prompt        = "Find the most recent order for customer {{email}}."
    },
  ]

  labels = [
    { key = "team", value = "support" },
    { key = "tier", value = "1" },
  ]
}

# Agent access is configured through permissions on this resource. The
# `archestra_team` reference enforces ordering so the team exists first.
resource "archestra_agent" "engineering_qa" {
  name          = "eng-qa"
  description   = "Engineering QA assistant"
  system_prompt = "You triage bug reports against the eng playbook."
  # Wire a specific provider key (e.g. an Anthropic key) instead
  # of relying on the org-wide default. The platform pairs the key with a model
  # row, so reference the `archestra_model` for "claude-sonnet-4-5".
  model_id       = archestra_model.claude_sonnet.id
  llm_api_key_id = archestra_model_provider.vault_backed.id
}

# Email-triggered agent — receive new chats via incoming email. The agent
# accepts mail from anyone in `acme.com` thanks to `internal` security mode.
resource "archestra_agent" "intake" {
  name          = "support-intake"
  description   = "Routes incoming email into chats"
  system_prompt = "Triage incoming customer emails into the right team."
  llm_model     = "gpt-4o-mini"

  incoming_email_enabled        = true
  incoming_email_security_mode  = "internal"
  incoming_email_allowed_domain = "acme.com"
}

# Agent Runtime worker — delegated work runs in its own container via the
# platform's runtime backend (e.g. the Kubernetes orchestrator).
# Auto-tool mode gives it every reachable tool; pair with
# `excluded_tool_ids` to carve some out.
resource "archestra_agent" "worker" {
  name          = "repo-worker"
  description   = "Runs delegated repository work in a dedicated runtime"
  system_prompt = "You run delegated repository work."

  access_all_tools            = true
  missing_credential_behavior = "warn"

  # Start this agent's runs on its own nodes. It keeps its environment's tools,
  # knowledge and network policy. Omit both to follow the environment.
  runtime_namespace = "archestra-untrusted"
  runtime_placement = "untrusted"

  runtime = {
    image              = "registry.example.com/repo-worker:latest"
    command            = ["run-worker"]
    inference_protocol = "anthropic"
    steer_mode         = "tmux_keys"
    privileged         = true

    # Choose organization-defined runtime tiers.
    tier     = "S"
    max_tier = "L"

    # Secrets never go in `environment` — declare them as credentials and
    # deposit values via `archestra_credential` (shared) or per user.
    credentials = [
      {
        key           = "GITHUB_TOKEN" # env var inside the run
        scope         = "per_user"
        credential_id = archestra_credential.github.key
        label         = "GitHub token"
        description   = "A personal token that can clone the repository and open pull requests."
        required      = true
      },
    ]

    max_cost_usd = 25
  }
}
