package provider

import (
	"context"
	"fmt"

	authpipe "github.com/authpipe-dev/authpipe-go"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &ConnectionDataSource{}
var _ datasource.DataSourceWithConfigure = &ConnectionDataSource{}

type ConnectionDataSource struct {
	client *authpipe.Client
}

type ConnectionDataSourceModel struct {
	ID             types.String `tfsdk:"id"`
	ProviderID     types.String `tfsdk:"provider_id"`
	ExternalUserID types.String `tfsdk:"external_user_id"`
	Status         types.String `tfsdk:"status"`
	CredentialType types.String `tfsdk:"credential_type"`
}

func NewConnectionDataSource() datasource.DataSource { return &ConnectionDataSource{} }

func (d *ConnectionDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*authpipe.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected DataSource Configure Type", fmt.Sprintf("Expected *authpipe.Client, got %T", req.ProviderData))
		return
	}
	d.client = client
}

func (d *ConnectionDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_connection"
}

func (d *ConnectionDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Look up an Authpipe connection.",
		Attributes: map[string]schema.Attribute{
			"id":               schema.StringAttribute{Required: true},
			"provider_id":      schema.StringAttribute{Computed: true},
			"external_user_id": schema.StringAttribute{Computed: true},
			"status":           schema.StringAttribute{Computed: true},
			"credential_type":  schema.StringAttribute{Computed: true},
		},
	}
}

func (d *ConnectionDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config ConnectionDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	conn, err := d.client.GetConnection(ctx, config.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read Connection Failed", err.Error())
		return
	}

	config.ProviderID = types.StringValue(conn.ProviderID)
	config.ExternalUserID = types.StringValue(conn.ExternalUserID)
	config.Status = types.StringValue(conn.Status)
	config.CredentialType = types.StringValue(conn.CredentialType)

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
