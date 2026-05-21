# litellm_unified_access_group - Full

resource "litellm_unified_access_group" "full" {
  access_group_name    = "test-unified-access-group-full"
  description          = "Terraform managed unified access group"
  access_model_names   = ["gpt-4o", "gpt-4o-mini", "claude-3-sonnet"]
  access_mcp_server_ids = ["mcp-prod", "mcp-dev"]
  access_agent_ids     = ["agent-prod"]
  assigned_team_ids    = ["team-prod"]
  assigned_key_ids     = ["key-prod"]
}

output "unified_access_group_full_id" {
  value = litellm_unified_access_group.full.id
}
