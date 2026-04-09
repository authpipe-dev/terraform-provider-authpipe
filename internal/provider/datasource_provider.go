package provider

import (
	"context"
	"fmt"

	authpipe "github.com/authpipe-dev/authpipe-go"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &ProviderDataSource{}
var _ datasource.DataSourceWithConfigure = &ProviderDataSource{}

type ProviderDataSource struct {
	client *authpipe.Client
}

type ProviderDataSourceModel struct {
	ID               types.String `tfsdk:"id"`
	Name             types.String `tfsdk:"name"`
	Logo             types.String `tfsdk:"logo"`
	Category         types.String `tfsdk:"category"`
	Tags             types.List   `tfsdk:"tags"`
	Verified         types.Bool   `tfsdk:"verified"`
	Description      types.String `tfsdk:"description"`
	AuthUser         types.Bool   `tfsdk:"auth_user"`
	AuthInstallation types.Bool   `tfsdk:"auth_installation"`
	AuthAPIKey       types.Bool   `tfsdk:"auth_api_key"`
}

func NewProviderDataSource() datasource.DataSource { return &ProviderDataSource{} }

func (d *ProviderDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*authpipe.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Type", fmt.Sprintf("Expected *authpipe.Client, got %T", req.ProviderData))
		return
	}
	d.client = client
}

func (d *ProviderDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_provider"
}

func (d *ProviderDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Look up a provider from the Authpipe catalog.",
		Attributes: map[string]schema.Attribute{
			"id":               schema.StringAttribute{Required: true, Description: "Provider slug (e.g., github, slack)."},
			"name":             schema.StringAttribute{Computed: true},
			"logo":             schema.StringAttribute{Computed: true, Description: "URL to the provider logo."},
			"category":         schema.StringAttribute{Computed: true},
			"tags":             schema.ListAttribute{Computed: true, ElementType: types.StringType},
			"verified":         schema.BoolAttribute{Computed: true, Description: "Whether the provider is verified by Authpipe."},
			"description":      schema.StringAttribute{Computed: true},
			"auth_user":        schema.BoolAttribute{Computed: true, Description: "Supports user-level OAuth."},
			"auth_installation": schema.BoolAttribute{Computed: true, Description: "Supports app/installation-level auth."},
			"auth_api_key":     schema.BoolAttribute{Computed: true, Description: "Supports API key auth."},
		},
	}
}

func (d *ProviderDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config ProviderDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	p, err := d.client.GetProvider(ctx, config.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read Provider Failed", err.Error())
		return
	}

	config.Name = types.StringValue(p.Name)
	config.Logo = types.StringValue(p.Logo)
	config.Category = types.StringValue(p.Category)
	config.Verified = types.BoolValue(p.Verified)
	config.Description = types.StringValue(p.Description)
	config.AuthUser = types.BoolValue(p.AuthUser)
	config.AuthInstallation = types.BoolValue(p.AuthInstallation)
	config.AuthAPIKey = types.BoolValue(p.AuthAPIKey)

	if len(p.Tags) > 0 {
		tagVals, diags := types.ListValueFrom(ctx, types.StringType, p.Tags)
		resp.Diagnostics.Append(diags...)
		config.Tags = tagVals
	} else {
		config.Tags = types.ListNull(types.StringType)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
