package provider

import (
	"context"
	"fmt"

	authpipe "github.com/authpipe-dev/authpipe-go"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &ProviderConfigResource{}
var _ resource.ResourceWithConfigure = &ProviderConfigResource{}

type ProviderConfigResource struct {
	client *authpipe.Client
}

type ProviderConfigResourceModel struct {
	ID          types.String `tfsdk:"id"`
	ProviderID  types.String `tfsdk:"provider_id"`
	ClientID    types.String `tfsdk:"client_id"`
	CallbackURL types.String `tfsdk:"callback_url"`
	Enabled     types.Bool   `tfsdk:"enabled"`
}

func NewProviderConfigResource() resource.Resource { return &ProviderConfigResource{} }

func (r *ProviderConfigResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *ProviderConfigResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_provider_config"
}

func (r *ProviderConfigResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an Authpipe provider configuration.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"provider_id": schema.StringAttribute{
				Required:      true,
				Description:   "Provider slug (e.g., github, slack).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"client_id":    schema.StringAttribute{Required: true, Description: "OAuth client ID."},
			"callback_url": schema.StringAttribute{Required: true, Description: "OAuth callback URL."},
			"enabled":      schema.BoolAttribute{Optional: true, Computed: true},
		},
	}
}

func (r *ProviderConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ProviderConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.client.CreateAuthSession(ctx, &authpipe.CreateAuthSessionParams{
		Provider:    plan.ProviderID.ValueString(),
		UserID:      "terraform",
		RedirectURL: plan.CallbackURL.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Create Provider Config Failed", err.Error())
		return
	}

	plan.ID = types.StringValue(result.SessionID)
	if plan.Enabled.IsNull() {
		plan.Enabled = types.BoolValue(true)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ProviderConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ProviderConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Read from API and update state — for now, keep existing state
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ProviderConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ProviderConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Update via API — for now, accept the plan
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ProviderConfigResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ProviderConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Delete via API — for now, just remove from state
}
