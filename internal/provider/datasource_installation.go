package provider

import (
	"context"
	"fmt"

	authpipe "github.com/authpipe-dev/authpipe-go"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &InstallationDataSource{}
var _ datasource.DataSourceWithConfigure = &InstallationDataSource{}

type InstallationDataSource struct {
	client *authpipe.Client
}

type InstallationDataSourceModel struct {
	ID                     types.String `tfsdk:"id"`
	ProviderID             types.String `tfsdk:"provider_id"`
	ProviderInstallationID types.String `tfsdk:"provider_installation_id"`
	Status                 types.String `tfsdk:"status"`
	InstalledBy            types.String `tfsdk:"installed_by"`
	InstalledAt            types.String `tfsdk:"installed_at"`
	TokenExpiresAt         types.String `tfsdk:"token_expires_at"`
}

func NewInstallationDataSource() datasource.DataSource { return &InstallationDataSource{} }

func (d *InstallationDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *InstallationDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_installation"
}

func (d *InstallationDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Look up an Authpipe installation.",
		Attributes: map[string]schema.Attribute{
			"id":                       schema.StringAttribute{Required: true},
			"provider_id":              schema.StringAttribute{Computed: true},
			"provider_installation_id": schema.StringAttribute{Computed: true},
			"status":                   schema.StringAttribute{Computed: true},
			"installed_by":             schema.StringAttribute{Computed: true, Description: "User who installed the app."},
			"installed_at":             schema.StringAttribute{Computed: true, Description: "When the app was installed."},
			"token_expires_at":         schema.StringAttribute{Computed: true, Description: "When the installation token expires."},
		},
	}
}

func (d *InstallationDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config InstallationDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	inst, err := d.client.GetInstallation(ctx, config.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read Installation Failed", err.Error())
		return
	}

	config.ProviderID = types.StringValue(inst.ProviderID)
	config.ProviderInstallationID = types.StringValue(inst.ProviderInstallationID)
	config.Status = types.StringValue(inst.Status)
	config.InstalledAt = types.StringValue(inst.InstalledAt)

	if inst.InstalledBy != nil {
		config.InstalledBy = types.StringValue(*inst.InstalledBy)
	} else {
		config.InstalledBy = types.StringNull()
	}

	if inst.TokenExpiresAt != nil {
		config.TokenExpiresAt = types.StringValue(*inst.TokenExpiresAt)
	} else {
		config.TokenExpiresAt = types.StringNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
