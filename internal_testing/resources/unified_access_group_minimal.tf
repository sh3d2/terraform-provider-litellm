# litellm_unified_access_group - Minimal

resource "litellm_unified_access_group" "minimal" {
  access_group_name = "test-unified-access-group-minimal"
}

output "unified_access_group_minimal_id" {
  value = litellm_unified_access_group.minimal.id
}
