package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &UnifiedAccessGroupResource{}
var _ resource.ResourceWithImportState = &UnifiedAccessGroupResource{}

func NewUnifiedAccessGroupResource() resource.Resource {
	return &UnifiedAccessGroupResource{}
}

type UnifiedAccessGroupResource struct {
	client *Client
}

type UnifiedAccessGroupResourceModel struct {
	ID                 types.String `tfsdk:"id"`
	AccessGroupID      types.String `tfsdk:"access_group_id"`
	AccessGroupName    types.String `tfsdk:"access_group_name"`
	Description        types.String `tfsdk:"description"`
	AccessModelNames   types.List   `tfsdk:"access_model_names"`
	AccessMCPServerIDs types.List   `tfsdk:"access_mcp_server_ids"`
	AccessAgentIDs     types.List   `tfsdk:"access_agent_ids"`
	AssignedTeamIDs    types.List   `tfsdk:"assigned_team_ids"`
	AssignedKeyIDs     types.List   `tfsdk:"assigned_key_ids"`
	CreatedAt          types.String `tfsdk:"created_at"`
	CreatedBy          types.String `tfsdk:"created_by"`
	UpdatedAt          types.String `tfsdk:"updated_at"`
	UpdatedBy          types.String `tfsdk:"updated_by"`
}

func (r *UnifiedAccessGroupResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_unified_access_group"
}

func (r *UnifiedAccessGroupResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a LiteLLM unified access group.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The unique identifier for this access group (same as access_group_id).",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"access_group_id": schema.StringAttribute{
				Description: "The unique identifier for this access group.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"access_group_name": schema.StringAttribute{
				Description: "The name of the access group.",
				Required:    true,
			},
			"description": schema.StringAttribute{
				Description: "Optional description for the access group.",
				Optional:    true,
				Computed:    true,
			},
			"access_model_names": schema.ListAttribute{
				Description: "List of model names included in this access group.",
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
			},
			"access_mcp_server_ids": schema.ListAttribute{
				Description: "List of MCP server IDs included in this access group.",
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
			},
			"access_agent_ids": schema.ListAttribute{
				Description: "List of agent IDs included in this access group.",
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
			},
			"assigned_team_ids": schema.ListAttribute{
				Description: "List of team IDs assigned to this access group.",
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
			},
			"assigned_key_ids": schema.ListAttribute{
				Description: "List of key IDs assigned to this access group.",
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
			},
			"created_at": schema.StringAttribute{
				Description: "Timestamp when the access group was created.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"created_by": schema.StringAttribute{
				Description: "User who created the access group.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"updated_at": schema.StringAttribute{
				Description: "Timestamp when the access group was last updated.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"updated_by": schema.StringAttribute{
				Description: "User who last updated the access group.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *UnifiedAccessGroupResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *Client, got: %T.", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *UnifiedAccessGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data UnifiedAccessGroupResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createReq := r.buildUnifiedAccessGroupRequest(ctx, &data, true)

	var result map[string]interface{}
	if err := r.client.DoRequestWithResponse(ctx, "POST", "/v1/unified_access_group", createReq, &result); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create unified access group: %s", err))
		return
	}

	if accessGroupID, ok := result["access_group_id"].(string); ok && accessGroupID != "" {
		data.AccessGroupID = types.StringValue(accessGroupID)
		data.ID = types.StringValue(accessGroupID)
	} else if data.AccessGroupID.IsUnknown() || data.AccessGroupID.IsNull() {
		data.AccessGroupID = data.AccessGroupName
		data.ID = data.AccessGroupName
	}

	if err := r.readUnifiedAccessGroup(ctx, &data); err != nil {
		resp.Diagnostics.AddWarning("Read Error", fmt.Sprintf("Unified access group created but failed to read back: %s", err))
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *UnifiedAccessGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data UnifiedAccessGroupResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.readUnifiedAccessGroup(ctx, &data); err != nil {
		if IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read unified access group: %s", err))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *UnifiedAccessGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data UnifiedAccessGroupResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state UnifiedAccessGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.ID = state.ID
	data.AccessGroupID = state.AccessGroupID
	if data.AccessGroupID.IsNull() || data.AccessGroupID.IsUnknown() || data.AccessGroupID.ValueString() == "" {
		data.AccessGroupID = state.ID
	}

	updateReq := r.buildUnifiedAccessGroupRequest(ctx, &data, false)
	endpoint := fmt.Sprintf("/v1/unified_access_group/%s", data.AccessGroupID.ValueString())

	var result map[string]interface{}
	if err := r.client.DoRequestWithResponse(ctx, "PUT", endpoint, updateReq, &result); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update unified access group: %s", err))
		return
	}

	if err := r.readUnifiedAccessGroup(ctx, &data); err != nil {
		resp.Diagnostics.AddWarning("Read Error", fmt.Sprintf("Unified access group updated but failed to read back: %s", err))
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *UnifiedAccessGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data UnifiedAccessGroupResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	endpoint := fmt.Sprintf("/v1/unified_access_group/%s", data.AccessGroupID.ValueString())
	if err := r.client.DoRequestWithResponse(ctx, "DELETE", endpoint, nil, nil); err != nil {
		if !IsNotFoundError(err) {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete unified access group: %s", err))
			return
		}
	}
}

func (r *UnifiedAccessGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("access_group_id"), req.ID)...)
}

func (r *UnifiedAccessGroupResource) buildUnifiedAccessGroupRequest(ctx context.Context, data *UnifiedAccessGroupResourceModel, includeName bool) map[string]interface{} {
	reqBody := map[string]interface{}{}
	if includeName {
		reqBody["access_group_name"] = data.AccessGroupName.ValueString()
	} else if !data.AccessGroupName.IsNull() && !data.AccessGroupName.IsUnknown() && data.AccessGroupName.ValueString() != "" {
		reqBody["access_group_name"] = data.AccessGroupName.ValueString()
	}

	if !data.Description.IsNull() && !data.Description.IsUnknown() && data.Description.ValueString() != "" {
		reqBody["description"] = data.Description.ValueString()
	}
	if !data.AccessModelNames.IsNull() && !data.AccessModelNames.IsUnknown() {
		var values []string
		data.AccessModelNames.ElementsAs(ctx, &values, false)
		reqBody["access_model_names"] = values
	}
	if !data.AccessMCPServerIDs.IsNull() && !data.AccessMCPServerIDs.IsUnknown() {
		var values []string
		data.AccessMCPServerIDs.ElementsAs(ctx, &values, false)
		reqBody["access_mcp_server_ids"] = values
	}
	if !data.AccessAgentIDs.IsNull() && !data.AccessAgentIDs.IsUnknown() {
		var values []string
		data.AccessAgentIDs.ElementsAs(ctx, &values, false)
		reqBody["access_agent_ids"] = values
	}
	if !data.AssignedTeamIDs.IsNull() && !data.AssignedTeamIDs.IsUnknown() {
		var values []string
		data.AssignedTeamIDs.ElementsAs(ctx, &values, false)
		reqBody["assigned_team_ids"] = values
	}
	if !data.AssignedKeyIDs.IsNull() && !data.AssignedKeyIDs.IsUnknown() {
		var values []string
		data.AssignedKeyIDs.ElementsAs(ctx, &values, false)
		reqBody["assigned_key_ids"] = values
	}

	return reqBody
}

func (r *UnifiedAccessGroupResource) readUnifiedAccessGroup(ctx context.Context, data *UnifiedAccessGroupResourceModel) error {
	accessGroupID := data.AccessGroupID.ValueString()
	if accessGroupID == "" {
		accessGroupID = data.ID.ValueString()
	}

	endpoint := fmt.Sprintf("/v1/unified_access_group/%s", accessGroupID)

	var result map[string]interface{}
	if err := r.client.DoRequestWithResponse(ctx, "GET", endpoint, nil, &result); err != nil {
		return err
	}

	if v, ok := result["access_group_id"].(string); ok && v != "" {
		data.AccessGroupID = types.StringValue(v)
		data.ID = types.StringValue(v)
	} else if data.AccessGroupID.IsUnknown() || data.AccessGroupID.IsNull() {
		data.AccessGroupID = types.StringValue(accessGroupID)
		data.ID = types.StringValue(accessGroupID)
	}

	if v, ok := result["access_group_name"].(string); ok {
		data.AccessGroupName = types.StringValue(v)
	}
	if v, ok := result["description"].(string); ok {
		data.Description = types.StringValue(v)
	} else if data.Description.IsUnknown() {
		data.Description = types.StringNull()
	}
	if err := setUnifiedAccessGroupList(ctx, &data.AccessModelNames, result["access_model_names"]); err != nil {
		return err
	}
	if err := setUnifiedAccessGroupList(ctx, &data.AccessMCPServerIDs, result["access_mcp_server_ids"]); err != nil {
		return err
	}
	if err := setUnifiedAccessGroupList(ctx, &data.AccessAgentIDs, result["access_agent_ids"]); err != nil {
		return err
	}
	if err := setUnifiedAccessGroupList(ctx, &data.AssignedTeamIDs, result["assigned_team_ids"]); err != nil {
		return err
	}
	if err := setUnifiedAccessGroupList(ctx, &data.AssignedKeyIDs, result["assigned_key_ids"]); err != nil {
		return err
	}
	if v, ok := result["created_at"].(string); ok {
		data.CreatedAt = types.StringValue(v)
	}
	if v, ok := result["created_by"].(string); ok {
		data.CreatedBy = types.StringValue(v)
	} else if data.CreatedBy.IsUnknown() {
		data.CreatedBy = types.StringNull()
	}
	if v, ok := result["updated_at"].(string); ok {
		data.UpdatedAt = types.StringValue(v)
	}
	if v, ok := result["updated_by"].(string); ok {
		data.UpdatedBy = types.StringValue(v)
	} else if data.UpdatedBy.IsUnknown() {
		data.UpdatedBy = types.StringNull()
	}

	return nil
}

func setUnifiedAccessGroupList(ctx context.Context, target *types.List, raw interface{}) error {
	switch values := raw.(type) {
	case []interface{}:
		list := make([]attr.Value, len(values))
		for i, value := range values {
			if str, ok := value.(string); ok {
				list[i] = types.StringValue(str)
			}
		}
		newValue, _ := types.ListValue(types.StringType, list)
		*target = newValue
	case []string:
		list := make([]attr.Value, len(values))
		for i, value := range values {
			list[i] = types.StringValue(value)
		}
		newValue, _ := types.ListValue(types.StringType, list)
		*target = newValue
	default:
		if target.IsUnknown() {
			newValue, _ := types.ListValue(types.StringType, []attr.Value{})
			*target = newValue
		}
	}

	return nil
}
