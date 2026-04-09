package provider

import (
	"context"
	"os"

	authpipe "github.com/authpipe-dev/authpipe-go"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type AuthpipeProvider struct {
	version string
	client  *authpipe.Client
}

type AuthpipeProviderModel struct {
	APIKey  types.String `tfsdk:"api_key"`
	BaseURL types.String `tfsdk:"base_url"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &AuthpipeProvider{version: version}
	}
}

func (p *AuthpipeProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "authpipe"
	resp.Version = p.version
}

func (p *AuthpipeProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage Authpipe resources as infrastructure-as-code.",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Authpipe API key. Can also be set via AUTHPIPE_API_KEY env var.",
			},
			"base_url": schema.StringAttribute{
				Optional:    true,
				Description: "Authpipe API base URL. Defaults to https://api.authpipe.dev.",
			},
		},
	}
}

func (p *AuthpipeProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config AuthpipeProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiKey := config.APIKey.ValueString()
	if apiKey == "" {
		apiKey = os.Getenv("AUTHPIPE_API_KEY")
	}
	if apiKey == "" {
		resp.Diagnostics.AddError("Missing API Key", "api_key must be set in provider config or AUTHPIPE_API_KEY env var")
		return
	}

	var opts []authpipe.Option
	baseURL := config.BaseURL.ValueString()
	if baseURL == "" {
		baseURL = os.Getenv("AUTHPIPE_BASE_URL")
	}
	if baseURL != "" {
		opts = append(opts, authpipe.WithBaseURL(baseURL))
	}

	p.client = authpipe.NewClient(apiKey, opts...)
	resp.DataSourceData = p.client
	resp.ResourceData = p.client
}

func (p *AuthpipeProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewWorkspaceResource,
		NewProviderConfigResource,
		NewApiKeyResource,
		NewWebhookConfigResource,
		NewCustomProviderResource,
	}
}

func (p *AuthpipeProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewProviderDataSource,
		NewInstallationDataSource,
		NewConnectionDataSource,
	}
}
