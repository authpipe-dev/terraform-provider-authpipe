package provider

import (
	"context"
	"fmt"

	authpipe "github.com/authpipe-dev/authpipe-go"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &ProviderDataSource{}
var _ datasource.DataSourceWithConfigure = &ProviderDataSource{}

type ProviderDataSource struct {
	client *authpipe.Client
}

type SetupInstructionsModel struct {
	Title        types.String `tfsdk:"title"`
	Steps        types.List   `tfsdk:"steps"`
	DocsURL      types.String `tfsdk:"docs_url"`
	CallbackNote types.String `tfsdk:"callback_note"`
}

type ProviderDataSourceModel struct {
	ID                types.String `tfsdk:"id"`
	Name              types.String `tfsdk:"name"`
	Logo              types.String `tfsdk:"logo"`
	Category          types.String `tfsdk:"category"`
	Tags              types.List   `tfsdk:"tags"`
	Verified          types.Bool   `tfsdk:"verified"`
	Description       types.String `tfsdk:"description"`
	AuthUser          types.Bool   `tfsdk:"auth_user"`
	AuthInstallation  types.Bool   `tfsdk:"auth_installation"`
	AuthAPIKey        types.Bool   `tfsdk:"auth_api_key"`
	InstallationType  types.String `tfsdk:"installation_type"`
	SetupInstructions types.Object `tfsdk:"setup_instructions"`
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

func setupInstructionsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"title":         types.StringType,
		"steps":         types.ListType{ElemType: types.StringType},
		"docs_url":      types.StringType,
		"callback_note": types.StringType,
	}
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
			"installation_type": schema.StringAttribute{Computed: true, Description: "Installation type for the provider."},
			"setup_instructions": schema.SingleNestedAttribute{
				Computed:    true,
				Description: "Setup instructions for configuring the provider.",
				Attributes: map[string]schema.Attribute{
					"title":         schema.StringAttribute{Computed: true, Description: "Title of the setup instructions."},
					"steps":         schema.ListAttribute{Computed: true, ElementType: types.StringType, Description: "List of setup steps."},
					"docs_url":      schema.StringAttribute{Computed: true, Description: "URL to the provider documentation."},
					"callback_note": schema.StringAttribute{Computed: true, Description: "Note about the OAuth callback URL."},
				},
			},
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
	config.InstallationType = types.StringValue(p.InstallationType)

	if len(p.Tags) > 0 {
		tagVals, diags := types.ListValueFrom(ctx, types.StringType, p.Tags)
		resp.Diagnostics.Append(diags...)
		config.Tags = tagVals
	} else {
		config.Tags = types.ListNull(types.StringType)
	}

	if p.SetupInstructions != nil {
		si := p.SetupInstructions
		stepVals, diags := types.ListValueFrom(ctx, types.StringType, si.Steps)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		siObj, diags := types.ObjectValue(setupInstructionsAttrTypes(), map[string]attr.Value{
			"title":         types.StringValue(si.Title),
			"steps":         stepVals,
			"docs_url":      types.StringValue(si.DocsURL),
			"callback_note": types.StringValue(si.CallbackNote),
		})
		resp.Diagnostics.Append(diags...)
		config.SetupInstructions = siObj
	} else {
		config.SetupInstructions = types.ObjectNull(setupInstructionsAttrTypes())
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
