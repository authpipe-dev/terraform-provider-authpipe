package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ProviderConfigResource struct{}
type ProviderConfigResourceModel struct {
	ID          types.String `tfsdk:"id"`
	ProviderID  types.String `tfsdk:"provider_id"`
	ClientID    types.String `tfsdk:"client_id"`
	CallbackURL types.String `tfsdk:"callback_url"`
	Enabled     types.Bool   `tfsdk:"enabled"`
}

func NewProviderConfigResource() resource.Resource { return &ProviderConfigResource{} }

func (r *ProviderConfigResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_provider_config"
}

func (r *ProviderConfigResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an Authpipe provider configuration.",
		Attributes: map[string]schema.Attribute{
			"id":           schema.StringAttribute{Computed: true},
			"provider_id":  schema.StringAttribute{Required: true, Description: "Provider slug (e.g., github, slack)."},
			"client_id":    schema.StringAttribute{Required: true, Description: "OAuth client ID."},
			"callback_url": schema.StringAttribute{Required: true, Description: "OAuth callback URL."},
			"enabled":      schema.BoolAttribute{Optional: true, Computed: true},
		},
	}
}

func (r *ProviderConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	// Stub: call controlplane API to create provider config
	resp.Diagnostics.AddWarning("Stub", "Provider config creation not yet wired to API")
}

func (r *ProviderConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// Stub
}

func (r *ProviderConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Stub
}

func (r *ProviderConfigResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Stub
}
