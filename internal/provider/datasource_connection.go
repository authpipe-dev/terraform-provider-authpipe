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
	ID               types.String `tfsdk:"id"`
	TenantID         types.String `tfsdk:"tenant_id"`
	UserID           types.String `tfsdk:"user_id"`
	Attachment       types.String `tfsdk:"attachment"`
	ProviderConfigID types.String `tfsdk:"provider_config_id"`
	InstallationID   types.String `tfsdk:"installation_id"`
	ExternalUserID   types.String `tfsdk:"external_user_id"`
	CredentialType   types.String `tfsdk:"credential_type"`
	Status           types.String `tfsdk:"status"`
	Scopes           types.List   `tfsdk:"scopes"`
	ConnectedAt      types.String `tfsdk:"connected_at"`
	UpdatedAt        types.String `tfsdk:"updated_at"`
	RevokedAt        types.String `tfsdk:"revoked_at"`
	TokenExpiresAt   types.String `tfsdk:"token_expires_at"`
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
			"id":                schema.StringAttribute{Required: true},
			"tenant_id":         schema.StringAttribute{Computed: true, Description: "Tenant that owns this connection."},
			"user_id":           schema.StringAttribute{Computed: true, Description: "User who owns this connection (if user-attached)."},
			"attachment":        schema.StringAttribute{Computed: true, Description: "Attachment mode: tenant or user."},
			"provider_config_id": schema.StringAttribute{Computed: true, Description: "Provider config that created this connection."},
			"installation_id":  schema.StringAttribute{Computed: true, Description: "Installation ID (if app-installed)."},
			"external_user_id": schema.StringAttribute{Computed: true},
			"credential_type":  schema.StringAttribute{Computed: true},
			"status":           schema.StringAttribute{Computed: true},
			"scopes":           schema.ListAttribute{Computed: true, ElementType: types.StringType, Description: "OAuth scopes granted."},
			"connected_at":     schema.StringAttribute{Computed: true},
			"updated_at":       schema.StringAttribute{Computed: true},
			"revoked_at":       schema.StringAttribute{Computed: true},
			"token_expires_at": schema.StringAttribute{Computed: true},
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

	config.TenantID = types.StringValue(conn.TenantID)
	config.Attachment = types.StringValue(conn.Attachment)
	config.ProviderConfigID = types.StringValue(conn.ProviderConfigID)
	config.ExternalUserID = types.StringValue(conn.ExternalUserID)
	config.CredentialType = types.StringValue(conn.CredentialType)
	config.Status = types.StringValue(conn.Status)
	config.ConnectedAt = types.StringValue(conn.ConnectedAt)

	if conn.UserID != "" {
		config.UserID = types.StringValue(conn.UserID)
	} else {
		config.UserID = types.StringNull()
	}

	if conn.InstallationID != nil {
		config.InstallationID = types.StringValue(*conn.InstallationID)
	} else {
		config.InstallationID = types.StringNull()
	}

	if conn.UpdatedAt != "" {
		config.UpdatedAt = types.StringValue(conn.UpdatedAt)
	} else {
		config.UpdatedAt = types.StringNull()
	}

	if conn.RevokedAt != "" {
		config.RevokedAt = types.StringValue(conn.RevokedAt)
	} else {
		config.RevokedAt = types.StringNull()
	}

	if conn.TokenExpiresAt != "" {
		config.TokenExpiresAt = types.StringValue(conn.TokenExpiresAt)
	} else {
		config.TokenExpiresAt = types.StringNull()
	}

	if len(conn.Scopes) > 0 {
		scopeVals, diags := types.ListValueFrom(ctx, types.StringType, conn.Scopes)
		resp.Diagnostics.Append(diags...)
		config.Scopes = scopeVals
	} else {
		config.Scopes = types.ListNull(types.StringType)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
