package provider

import (
	"context"
	"encoding/json"
	"fmt"

	authpipe "github.com/authpipe-dev/authpipe-go"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &CustomProviderResource{}
var _ resource.ResourceWithConfigure = &CustomProviderResource{}

type CustomProviderResource struct {
	client *authpipe.Client
}

type CustomProviderResourceModel struct {
	CustomProviderID types.String `tfsdk:"custom_provider_id"`
	Name             types.String `tfsdk:"name"`
	AuthUser         types.String `tfsdk:"auth_user"`
	AuthInstallation types.String `tfsdk:"auth_installation"`
	AuthAPIKey       types.String `tfsdk:"auth_api_key"`
	HealthCheck      types.String `tfsdk:"health_check"`
	CreatedAt        types.String `tfsdk:"created_at"`
}

func NewCustomProviderResource() resource.Resource { return &CustomProviderResource{} }

func (r *CustomProviderResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*authpipe.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected *authpipe.Client, got %T", req.ProviderData))
		return
	}
	r.client = client
}

func (r *CustomProviderResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_custom_provider"
}

func (r *CustomProviderResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an Authpipe custom provider definition.",
		Attributes: map[string]schema.Attribute{
			"custom_provider_id": schema.StringAttribute{
				Required:      true,
				Description:   "Unique provider ID slug (e.g., my-internal-api).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Display name for the custom provider.",
			},
			"auth_user": schema.StringAttribute{
				Optional:    true,
				Description: "User-level auth configuration (JSON).",
			},
			"auth_installation": schema.StringAttribute{
				Optional:    true,
				Description: "Installation-level auth configuration (JSON).",
			},
			"auth_api_key": schema.StringAttribute{
				Optional:    true,
				Description: "API key auth configuration (JSON).",
			},
			"health_check": schema.StringAttribute{
				Optional:    true,
				Description: "Health check configuration (JSON).",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "When the custom provider was created.",
			},
		},
	}
}

func (r *CustomProviderResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CustomProviderResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params := &authpipe.CreateCustomProviderParams{
		ID:   plan.CustomProviderID.ValueString(),
		Name: plan.Name.ValueString(),
	}

	if !plan.AuthUser.IsNull() && !plan.AuthUser.IsUnknown() {
		params.AuthUser = json.RawMessage(plan.AuthUser.ValueString())
	}
	if !plan.AuthInstallation.IsNull() && !plan.AuthInstallation.IsUnknown() {
		params.AuthInstallation = json.RawMessage(plan.AuthInstallation.ValueString())
	}
	if !plan.AuthAPIKey.IsNull() && !plan.AuthAPIKey.IsUnknown() {
		params.AuthAPIKey = json.RawMessage(plan.AuthAPIKey.ValueString())
	}
	if !plan.HealthCheck.IsNull() && !plan.HealthCheck.IsUnknown() {
		params.HealthCheck = json.RawMessage(plan.HealthCheck.ValueString())
	}

	cp, err := r.client.CreateCustomProvider(ctx, params)
	if err != nil {
		resp.Diagnostics.AddError("Create Custom Provider Failed", err.Error())
		return
	}

	r.mapResponseToState(cp, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *CustomProviderResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CustomProviderResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	cp, err := r.client.GetCustomProvider(ctx, state.CustomProviderID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read Custom Provider Failed", err.Error())
		return
	}

	r.mapResponseToState(cp, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *CustomProviderResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CustomProviderResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state CustomProviderResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params := &authpipe.UpdateCustomProviderParams{
		Name: plan.Name.ValueString(),
	}

	if !plan.AuthUser.IsNull() && !plan.AuthUser.IsUnknown() {
		params.AuthUser = json.RawMessage(plan.AuthUser.ValueString())
	}
	if !plan.AuthInstallation.IsNull() && !plan.AuthInstallation.IsUnknown() {
		params.AuthInstallation = json.RawMessage(plan.AuthInstallation.ValueString())
	}
	if !plan.AuthAPIKey.IsNull() && !plan.AuthAPIKey.IsUnknown() {
		params.AuthAPIKey = json.RawMessage(plan.AuthAPIKey.ValueString())
	}
	if !plan.HealthCheck.IsNull() && !plan.HealthCheck.IsUnknown() {
		params.HealthCheck = json.RawMessage(plan.HealthCheck.ValueString())
	}

	cp, err := r.client.UpdateCustomProvider(ctx, state.CustomProviderID.ValueString(), params)
	if err != nil {
		resp.Diagnostics.AddError("Update Custom Provider Failed", err.Error())
		return
	}

	r.mapResponseToState(cp, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *CustomProviderResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CustomProviderResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteCustomProvider(ctx, state.CustomProviderID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Delete Custom Provider Failed", err.Error())
		return
	}
}

func (r *CustomProviderResource) mapResponseToState(cp *authpipe.CustomProvider, state *CustomProviderResourceModel) {
	state.CustomProviderID = types.StringValue(cp.ID)
	state.Name = types.StringValue(cp.Name)
	state.CreatedAt = types.StringValue(cp.CreatedAt)

	if len(cp.AuthUser) > 0 && string(cp.AuthUser) != "null" {
		state.AuthUser = types.StringValue(string(cp.AuthUser))
	} else if state.AuthUser.IsNull() || state.AuthUser.IsUnknown() {
		state.AuthUser = types.StringNull()
	}

	if len(cp.AuthInstallation) > 0 && string(cp.AuthInstallation) != "null" {
		state.AuthInstallation = types.StringValue(string(cp.AuthInstallation))
	} else if state.AuthInstallation.IsNull() || state.AuthInstallation.IsUnknown() {
		state.AuthInstallation = types.StringNull()
	}

	if len(cp.AuthAPIKey) > 0 && string(cp.AuthAPIKey) != "null" {
		state.AuthAPIKey = types.StringValue(string(cp.AuthAPIKey))
	} else if state.AuthAPIKey.IsNull() || state.AuthAPIKey.IsUnknown() {
		state.AuthAPIKey = types.StringNull()
	}

	if len(cp.HealthCheck) > 0 && string(cp.HealthCheck) != "null" {
		state.HealthCheck = types.StringValue(string(cp.HealthCheck))
	} else if state.HealthCheck.IsNull() || state.HealthCheck.IsUnknown() {
		state.HealthCheck = types.StringNull()
	}
}
