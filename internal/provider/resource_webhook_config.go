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

var _ resource.Resource = &WebhookConfigResource{}
var _ resource.ResourceWithConfigure = &WebhookConfigResource{}

type WebhookConfigResource struct {
	client *authpipe.Client
}

type WebhookConfigResourceModel struct {
	WebhookURL types.String `tfsdk:"webhook_url"`
	Secret     types.String `tfsdk:"secret"`
	HasSecret1 types.Bool   `tfsdk:"has_secret_1"`
	HasSecret2 types.Bool   `tfsdk:"has_secret_2"`
}

func NewWebhookConfigResource() resource.Resource { return &WebhookConfigResource{} }

func (r *WebhookConfigResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *WebhookConfigResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_webhook_config"
}

func (r *WebhookConfigResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the Authpipe webhook configuration. To change the URL, delete and recreate.",
		Attributes: map[string]schema.Attribute{
			"webhook_url": schema.StringAttribute{
				Required:      true,
				Description:   "URL where Authpipe sends webhook events.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"secret": schema.StringAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "Webhook signing secret. Only populated on creation.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"has_secret_1": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether signing secret slot 1 is set.",
			},
			"has_secret_2": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether signing secret slot 2 is set.",
			},
		},
	}
}

func (r *WebhookConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan WebhookConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.client.SetWebhookConfig(ctx, &authpipe.SetWebhookConfigParams{
		WebhookURL: plan.WebhookURL.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Create Webhook Config Failed", err.Error())
		return
	}

	plan.WebhookURL = types.StringValue(result.WebhookURL)
	plan.Secret = types.StringValue(result.Secret)

	// Read back to get has_secret fields
	wc, err := r.client.GetWebhookConfig(ctx)
	if err != nil {
		plan.HasSecret1 = types.BoolValue(true)
		plan.HasSecret2 = types.BoolValue(false)
	} else {
		plan.HasSecret1 = types.BoolValue(wc.HasSecret1)
		plan.HasSecret2 = types.BoolValue(wc.HasSecret2)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *WebhookConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state WebhookConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	wc, err := r.client.GetWebhookConfig(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Read Webhook Config Failed", err.Error())
		return
	}

	state.WebhookURL = types.StringValue(wc.WebhookURL)
	state.HasSecret1 = types.BoolValue(wc.HasSecret1)
	state.HasSecret2 = types.BoolValue(wc.HasSecret2)
	// secret is preserved from state — API only returns it on creation
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *WebhookConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// webhook_url has RequiresReplace, so updates should not reach here.
	resp.Diagnostics.AddError("Update Not Supported", "Webhook config cannot be updated; delete and recreate to change the URL.")
}

func (r *WebhookConfigResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	err := r.client.DeleteWebhookConfig(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Delete Webhook Config Failed", err.Error())
		return
	}
}
