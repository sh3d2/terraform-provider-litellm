# litellm_unified_access_group (Resource)

Manages a unified access group in LiteLLM.

Unified access groups are the newer access-group model exposed by the LiteLLM
proxy under `/v1/unified_access_group`. They support models, MCP servers,
agents, teams, and keys in a single resource.

## Example Usage

```hcl
resource "litellm_unified_access_group" "example" {
  access_group_name = "production-models"
  description       = "Models approved for production workloads"

  access_model_names = [
    "gpt-4o",
    "claude-sonnet-4",
  ]

  assigned_team_ids = ["team-prod"]
  assigned_key_ids  = ["sk-prod"]
}
```

## Argument Reference

The following arguments are supported:

- `access_group_name` - (Required) Human-readable name for the access group.
- `description` - (Optional) Description of the access group.
- `access_model_names` - (Optional) List of model names included in the access group.
- `access_mcp_server_ids` - (Optional) List of MCP server IDs included in the access group.
- `access_agent_ids` - (Optional) List of agent IDs included in the access group.
- `assigned_team_ids` - (Optional) List of team IDs assigned to this access group.
- `assigned_key_ids` - (Optional) List of key IDs assigned to this access group.

## Attribute Reference

In addition to the arguments above, the following attributes are exported:

- `id` - The access group ID.
- `access_group_id` - The access group ID returned by LiteLLM.
- `created_at` - Creation timestamp.
- `created_by` - Creator identifier, if returned by the API.
- `updated_at` - Last update timestamp.
- `updated_by` - Last updater identifier, if returned by the API.

## Import

Unified access groups can be imported using the access group ID:

```shell
terraform import litellm_unified_access_group.example <access-group-id>
```
