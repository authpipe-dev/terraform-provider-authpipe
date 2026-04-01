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
	ID       types.String `tfsdk:"id"`
	Name     types.String `tfsdk:"name"`
	Category types.String `tfsdk:"category"`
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
			"id":       schema.StringAttribute{Required: true, Description: "Provider slug (e.g., github, slack)."},
			"name":     schema.StringAttribute{Computed: true},
			"category": schema.StringAttribute{Computed: true},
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
	config.Category = types.StringValue(p.Category)

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
