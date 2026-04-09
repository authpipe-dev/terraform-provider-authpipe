package provider

import (
	"context"
	"fmt"

	authpipe "github.com/authpipe-dev/authpipe-go"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &WorkspaceResource{}
var _ resource.ResourceWithConfigure = &WorkspaceResource{}
var _ resource.ResourceWithImportState = &WorkspaceResource{}

type WorkspaceResource struct {
	client *authpipe.Client
}

type WorkspaceResourceModel struct {
	ID        types.String `tfsdk:"id"`
	Name      types.String `tfsdk:"name"`
	Tier      types.String `tfsdk:"tier"`
	CreatedAt types.String `tfsdk:"created_at"`
}

func NewWorkspaceResource() resource.Resource { return &WorkspaceResource{} }

func (r *WorkspaceResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*authpipe.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Type", fmt.Sprintf("Expected *authpipe.Client, got %T", req.ProviderData))
		return
	}
	r.client = client
}

func (r *WorkspaceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workspace"
}

func (r *WorkspaceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an Authpipe workspace. Workspaces are created externally (e.g., via Clerk webhook). Use terraform import to adopt an existing workspace.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:      true,
				Description:   "Workspace ID. Workspaces cannot be created via API; import an existing workspace by ID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Workspace display name.",
			},
			"tier": schema.StringAttribute{
				Computed:    true,
				Description: "Workspace tier (e.g., free, pro).",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "When the workspace was created.",
			},
		},
	}
}

func (r *WorkspaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan WorkspaceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Workspaces cannot be created via API. The user provides the ID of an
	// existing workspace and we adopt it by reading + optionally updating name.
	ws, err := r.client.GetWorkspace(ctx, plan.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Workspace Not Found", fmt.Sprintf("Cannot find workspace %s. Workspaces are created externally (e.g., via Clerk webhook): %s", plan.ID.ValueString(), err.Error()))
		return
	}

	// Update name if different from current
	if plan.Name.ValueString() != ws.Name {
		ws, err = r.client.UpdateWorkspace(ctx, plan.ID.ValueString(), &authpipe.UpdateWorkspaceParams{
			Name: plan.Name.ValueString(),
		})
		if err != nil {
			resp.Diagnostics.AddError("Update Workspace Failed", err.Error())
			return
		}
	}

	plan.Name = types.StringValue(ws.Name)
	plan.Tier = types.StringValue(ws.Tier)
	plan.CreatedAt = types.StringValue(ws.CreatedAt)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *WorkspaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state WorkspaceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ws, err := r.client.GetWorkspace(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read Workspace Failed", err.Error())
		return
	}

	state.Name = types.StringValue(ws.Name)
	state.Tier = types.StringValue(ws.Tier)
	state.CreatedAt = types.StringValue(ws.CreatedAt)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *WorkspaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan WorkspaceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state WorkspaceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ws, err := r.client.UpdateWorkspace(ctx, state.ID.ValueString(), &authpipe.UpdateWorkspaceParams{
		Name: plan.Name.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Update Workspace Failed", err.Error())
		return
	}

	plan.ID = state.ID
	plan.Name = types.StringValue(ws.Name)
	plan.Tier = types.StringValue(ws.Tier)
	plan.CreatedAt = types.StringValue(ws.CreatedAt)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *WorkspaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Workspaces are managed externally; removing from state only.
	// No API delete call — the workspace continues to exist.
}

func (r *WorkspaceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
