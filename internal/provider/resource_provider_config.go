package provider

import (
	"context"
	"fmt"

	authpipe "github.com/authpipe-dev/authpipe-go"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &ProviderConfigResource{}
var _ resource.ResourceWithConfigure = &ProviderConfigResource{}

type ProviderConfigResource struct {
	client *authpipe.Client
}

type ProviderConfigResourceModel struct {
	ID               types.String `tfsdk:"id"`
	ProviderID       types.String `tfsdk:"provider_id"`
	ClientID         types.String `tfsdk:"client_id"`
	ClientSecret     types.String `tfsdk:"client_secret"`
	OAuthRedirectURL types.String `tfsdk:"oauth_redirect_url"`
	Attachment       types.String `tfsdk:"attachment"`
	Scopes           types.List   `tfsdk:"scopes"`
	BotScopes        types.List   `tfsdk:"bot_scopes"`
	SigningKey       types.String `tfsdk:"signing_key"`
	Enabled          types.Bool   `tfsdk:"enabled"`
	CreatedAt        types.String `tfsdk:"created_at"`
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
			"client_id": schema.StringAttribute{
				Required:    true,
				Description: "OAuth client ID.",
			},
			"client_secret": schema.StringAttribute{
				Required:    true,
				Sensitive:   true,
				Description: "OAuth client secret. Write-only; not returned by the API after creation.",
			},
			"oauth_redirect_url": schema.StringAttribute{
				Required:    true,
				Description: "OAuth redirect URL.",
			},
			"attachment": schema.StringAttribute{
				Required:      true,
				Description:   "Attachment mode: tenant or user.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators: []validator.String{
					stringvalidator.OneOf("tenant", "user"),
				},
			},
			"scopes": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "OAuth scopes to request.",
			},
			"bot_scopes": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Bot scopes (e.g., for Slack bot tokens).",
			},
			"signing_key": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Signing key for webhook verification. Write-only; not returned by the API.",
			},
			"enabled": schema.BoolAttribute{
				Optional: true,
				Computed: true,
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "When the provider config was created.",
			},
		},
	}
}

func (r *ProviderConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ProviderConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	enabled := true
	if !plan.Enabled.IsNull() && !plan.Enabled.IsUnknown() {
		enabled = plan.Enabled.ValueBool()
	}

	params := &authpipe.CreateProviderConfigParams{
		ProviderID:       plan.ProviderID.ValueString(),
		ClientID:         plan.ClientID.ValueString(),
		ClientSecret:     plan.ClientSecret.ValueString(),
		OAuthRedirectURL: plan.OAuthRedirectURL.ValueString(),
		Attachment:       plan.Attachment.ValueString(),
		Enabled:          enabled,
	}

	if !plan.Scopes.IsNull() && !plan.Scopes.IsUnknown() {
		var scopes []string
		resp.Diagnostics.Append(plan.Scopes.ElementsAs(ctx, &scopes, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		params.Scopes = scopes
	}

	if !plan.BotScopes.IsNull() && !plan.BotScopes.IsUnknown() {
		var botScopes []string
		resp.Diagnostics.Append(plan.BotScopes.ElementsAs(ctx, &botScopes, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		params.BotScopes = botScopes
	}

	if !plan.SigningKey.IsNull() && !plan.SigningKey.IsUnknown() {
		params.SigningKey = plan.SigningKey.ValueString()
	}

	pc, err := r.client.CreateProviderConfig(ctx, params)
	if err != nil {
		resp.Diagnostics.AddError("Create Provider Config Failed", err.Error())
		return
	}

	plan.ID = types.StringValue(pc.ID)
	plan.Enabled = types.BoolValue(pc.Enabled)
	plan.CreatedAt = types.StringValue(pc.CreatedAt)
	plan.Attachment = types.StringValue(pc.Attachment)

	// Set scopes from response
	if len(pc.Scopes) > 0 {
		scopeVals, diags := types.ListValueFrom(ctx, types.StringType, pc.Scopes)
		resp.Diagnostics.Append(diags...)
		plan.Scopes = scopeVals
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ProviderConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ProviderConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	pc, err := r.client.GetProviderConfig(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read Provider Config Failed", err.Error())
		return
	}

	state.ProviderID = types.StringValue(pc.ProviderID)
	state.ClientID = types.StringValue(pc.ClientID)
	state.OAuthRedirectURL = types.StringValue(pc.OAuthRedirectURL)
	state.Attachment = types.StringValue(pc.Attachment)
	state.Enabled = types.BoolValue(pc.Enabled)
	state.CreatedAt = types.StringValue(pc.CreatedAt)

	// Set scopes from response
	if len(pc.Scopes) > 0 {
		scopeVals, diags := types.ListValueFrom(ctx, types.StringType, pc.Scopes)
		resp.Diagnostics.Append(diags...)
		state.Scopes = scopeVals
	} else if !state.Scopes.IsNull() {
		state.Scopes = types.ListNull(types.StringType)
	}

	// client_secret, signing_key, bot_scopes are write-only; preserve from state
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ProviderConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ProviderConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state ProviderConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params := &authpipe.UpdateProviderConfigParams{
		ClientID:         plan.ClientID.ValueString(),
		ClientSecret:     plan.ClientSecret.ValueString(),
		OAuthRedirectURL: plan.OAuthRedirectURL.ValueString(),
		Enabled:          plan.Enabled.ValueBoolPointer(),
	}

	if !plan.Scopes.IsNull() && !plan.Scopes.IsUnknown() {
		var scopes []string
		resp.Diagnostics.Append(plan.Scopes.ElementsAs(ctx, &scopes, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		params.Scopes = scopes
	}

	if !plan.BotScopes.IsNull() && !plan.BotScopes.IsUnknown() {
		var botScopes []string
		resp.Diagnostics.Append(plan.BotScopes.ElementsAs(ctx, &botScopes, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		params.BotScopes = botScopes
	}

	if !plan.SigningKey.IsNull() && !plan.SigningKey.IsUnknown() {
		params.SigningKey = plan.SigningKey.ValueString()
	}

	pc, err := r.client.UpdateProviderConfig(ctx, state.ID.ValueString(), params)
	if err != nil {
		resp.Diagnostics.AddError("Update Provider Config Failed", err.Error())
		return
	}

	plan.ID = state.ID
	plan.Enabled = types.BoolValue(pc.Enabled)
	plan.CreatedAt = types.StringValue(pc.CreatedAt)
	plan.Attachment = types.StringValue(pc.Attachment)

	// Set scopes from response
	if len(pc.Scopes) > 0 {
		scopeVals, diags := types.ListValueFrom(ctx, types.StringType, pc.Scopes)
		resp.Diagnostics.Append(diags...)
		plan.Scopes = scopeVals
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ProviderConfigResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ProviderConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteProviderConfig(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Delete Provider Config Failed", err.Error())
		return
	}
}
