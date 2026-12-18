resource "archestra_service_account" "example" {
  name        = "Deployment automation"
  description = "Deploys agents from CI"
  role        = "member"
}

# Runs the Client Calls agent with Joey's own connections (his Slack, his
# calendar), once Joey approves it under Account → Acting on your behalf.
data "archestra_user" "joey" {
  email = "joey@example.com"
}

resource "archestra_service_account" "client_calls" {
  name = "Client Calls"
  role = "member"

  on_behalf_of = {
    user_id   = data.archestra_user.joey.id
    agent_ids = [archestra_agent.client_calls.id]
  }
}
