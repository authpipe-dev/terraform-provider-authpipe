package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type InstallationDataSource struct{}
type InstallationDataSourceModel struct {
	ID                     types.String `tfsdk:"id"`
	ProviderID             types.String `tfsdk:"provider_id"`
	ProviderInstallationID types.String `tfsdk:"provider_installation_id"`
	Status                 types.String `tfsdk:"status"`
}

func NewInstallationDataSource() datasource.DataSource { return &InstallationDataSource{} }

func (d *InstallationDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_installation"
}

func (d *InstallationDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Look up an Authpipe installation.",
		Attributes: map[string]schema.Attribute{
			"id":                        schema.StringAttribute{Required: true},
			"provider_id":               schema.StringAttribute{Computed: true},
			"provider_installation_id":  schema.StringAttribute{Computed: true},
			"status":                    schema.StringAttribute{Computed: true},
		},
	}
}

func (d *InstallationDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	// Stub
}
