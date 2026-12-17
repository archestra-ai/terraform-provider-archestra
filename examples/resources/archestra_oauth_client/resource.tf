resource "archestra_oauth_client" "example" {
  name       = "llm-application"
  scopes     = ["llm:proxy"]
  grant_type = "client_credentials"
  provider_api_keys = [{
    provider            = "openai"
    provider_api_key_id = archestra_model_provider.example.id
  }]
  # Changing this value rotates the secret and preserves the client ID.
  rotation_nonce = "1"
}

resource "archestra_oauth_client" "a2a_application" {
  name   = "traced-a2a-application"
  scopes = ["a2a"]
  # Agent runs continue the trace named in each request's traceparent header.
  a2a_trace_mode = "caller"
}
