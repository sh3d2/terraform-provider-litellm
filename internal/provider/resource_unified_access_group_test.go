package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnifiedAccessGroupBuildRequest(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	models, _ := types.ListValue(types.StringType, []attr.Value{
		types.StringValue("gpt-4o"),
		types.StringValue("claude-sonnet-4"),
	})

	mcpServers, _ := types.ListValue(types.StringType, []attr.Value{
		types.StringValue("mcp-prod"),
	})

	agents, _ := types.ListValue(types.StringType, []attr.Value{
		types.StringValue("agent-prod"),
	})

	teams, _ := types.ListValue(types.StringType, []attr.Value{
		types.StringValue("team-prod"),
	})

	keys, _ := types.ListValue(types.StringType, []attr.Value{
		types.StringValue("key-prod"),
	})

	res := &UnifiedAccessGroupResource{}
	data := &UnifiedAccessGroupResourceModel{
		AccessGroupName:    types.StringValue("production-models"),
		Description:        types.StringValue("Prod only"),
		AccessModelNames:   models,
		AccessMCPServerIDs: mcpServers,
		AccessAgentIDs:     agents,
		AssignedTeamIDs:    teams,
		AssignedKeyIDs:     keys,
	}

	reqBody := res.buildUnifiedAccessGroupRequest(ctx, data, true)

	if reqBody["access_group_name"] != "production-models" {
		t.Fatalf("access_group_name = %v, want production-models", reqBody["access_group_name"])
	}
	if reqBody["description"] != "Prod only" {
		t.Fatalf("description = %v, want Prod only", reqBody["description"])
	}
}

func TestUnifiedAccessGroupReadResolvesUnknownCollections(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"access_group_id":       "uag-123",
			"access_group_name":     "production-models",
			"description":           "Prod only",
			"access_model_names":    []interface{}{"gpt-4o", "claude-sonnet-4"},
			"access_mcp_server_ids": []interface{}{},
			"access_agent_ids":      []interface{}{"agent-prod"},
			"assigned_team_ids":     []interface{}{"team-prod"},
			"assigned_key_ids":      []interface{}{"key-prod"},
			"created_at":            "2026-05-21T10:00:00Z",
			"created_by":            "admin",
			"updated_at":            "2026-05-21T11:00:00Z",
			"updated_by":            "admin",
		})
	}))
	defer server.Close()

	res := &UnifiedAccessGroupResource{
		client: &Client{
			APIBase:    server.URL,
			APIKey:     "test-key",
			HTTPClient: server.Client(),
		},
	}

	data := &UnifiedAccessGroupResourceModel{
		ID:                 types.StringValue("uag-123"),
		AccessGroupID:      types.StringValue("uag-123"),
		AccessGroupName:    types.StringValue("production-models"),
		AccessModelNames:   types.ListUnknown(types.StringType),
		AccessMCPServerIDs: types.ListUnknown(types.StringType),
		AccessAgentIDs:     types.ListUnknown(types.StringType),
		AssignedTeamIDs:    types.ListUnknown(types.StringType),
		AssignedKeyIDs:     types.ListUnknown(types.StringType),
		Description:        types.StringUnknown(),
		CreatedBy:          types.StringUnknown(),
		UpdatedBy:          types.StringUnknown(),
	}

	if err := res.readUnifiedAccessGroup(context.Background(), data); err != nil {
		t.Fatalf("readUnifiedAccessGroup returned error: %v", err)
	}

	if data.AccessGroupID.ValueString() != "uag-123" {
		t.Fatalf("access_group_id = %q, want %q", data.AccessGroupID.ValueString(), "uag-123")
	}
	if data.AccessModelNames.IsUnknown() {
		t.Fatal("access_model_names should be known after read")
	}
	if data.AccessMCPServerIDs.IsUnknown() {
		t.Fatal("access_mcp_server_ids should be known after read")
	}
	if data.CreatedBy.IsUnknown() || data.UpdatedBy.IsUnknown() {
		t.Fatal("created_by and updated_by should be known after read")
	}
}
