package provider

import (
	"context"
	"fmt"
	"os"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/1Password/terraform-provider-onepassword/v3/internal/onepassword"
)

// Ensure ScaffoldingProvider satisfies various provider interfaces.
var _ provider.Provider = &OnePasswordProvider{}
var _ provider.ProviderWithFunctions = &OnePasswordProvider{}

// OnePasswordProvider defines the provider implementation.
type OnePasswordProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and run locally, and "test" when running acceptance
	// testing.
	version string
}

// OnePasswordProviderModel describes the provider data model.
type OnePasswordProviderModel struct {
	ConnectHost         types.String `tfsdk:"connect_url"`
	ConnectToken        types.String `tfsdk:"connect_token"`
	ServiceAccountToken types.String `tfsdk:"service_account_token"`
	Account             types.String `tfsdk:"account"`
	ArchiveOnDestroy    types.Bool   `tfsdk:"archive_on_destroy"`
	// Old field names - these are deprecated and will be removed in a future version.
	ConnectHostOld  types.String `tfsdk:"url"`
	ConnectTokenOld types.String `tfsdk:"token"`
}

func (p *OnePasswordProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "onepassword"
	resp.Version = p.version
}

func (p *OnePasswordProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"connect_url": schema.StringAttribute{
				MarkdownDescription: "The HTTP(S) URL where your 1Password Connect server can be found. Can also be sourced `OP_CONNECT_HOST` environment variable. Provider will use 1Password Connect server if set.",
				Optional:            true,
			},
			"connect_token": schema.StringAttribute{
				MarkdownDescription: "A valid token for your 1Password Connect server. Can also be sourced from `OP_CONNECT_TOKEN` environment variable. Provider will use 1Password Connect server if set.",
				Optional:            true,
				Sensitive:           true,
			},
			"url": schema.StringAttribute{
				MarkdownDescription: "The HTTP(S) URL where your 1Password Connect server can be found. Can also be sourced `OP_CONNECT_HOST` environment variable. Provider will use 1Password Connect server if set. Deprecated: Use `connect_url` instead.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.ConflictsWith(
						path.Expressions{
							path.MatchRoot("connect_url"),
						}...,
					),
				},
				DeprecationMessage: "The \"url\" field is deprecated and will be removed in a future version. Use \"connect_url\" instead.",
			},
			"token": schema.StringAttribute{
				MarkdownDescription: "A valid token for your 1Password Connect server. Can also be sourced from `OP_CONNECT_TOKEN` environment variable. Provider will use 1Password Connect server if set. Deprecated: Use `connect_token` instead.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.ConflictsWith(
						path.Expressions{
							path.MatchRoot("connect_token"),
						}...,
					),
				},
				DeprecationMessage: "The \"token\" field is deprecated and will be removed in a future version. Use \"connect_token\" instead.",
			},
			"service_account_token": schema.StringAttribute{
				MarkdownDescription: "A valid 1Password service account token. Can also be sourced from `OP_SERVICE_ACCOUNT_TOKEN` environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
			"account": schema.StringAttribute{
				Description: "A valid account name or ID to use desktop app authentication. Can also be sourced from `OP_ACCOUNT` environment variable.",
				Optional:    true,
			},
			"archive_on_destroy": schema.BoolAttribute{
				MarkdownDescription: "Whether to archive items instead of deleting them when they are destroyed or replaced. Defaults to `false`. Only supported with `service_account_token` or `account`, because 1Password Connect can't archive items.",
				Optional:            true,
			},
		},
	}
}

func (p *OnePasswordProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config OnePasswordProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Default values to environment variables, but override
	// with Terraform configuration value if set.

	connectHost := os.Getenv("OP_CONNECT_HOST")
	connectToken := os.Getenv("OP_CONNECT_TOKEN")
	serviceAccountToken := os.Getenv("OP_SERVICE_ACCOUNT_TOKEN")
	account := os.Getenv("OP_ACCOUNT")

	// Configuration values are now available.
	if !config.ConnectHost.IsNull() {
		connectHost = config.ConnectHost.ValueString()
	}
	if !config.ConnectToken.IsNull() {
		connectToken = config.ConnectToken.ValueString()
	}

	// Old field names - these are deprecated and will be removed in a future version.
	if !config.ConnectHostOld.IsNull() {
		connectHost = config.ConnectHostOld.ValueString()
	}
	if !config.ConnectTokenOld.IsNull() {
		connectToken = config.ConnectTokenOld.ValueString()
	}

	if !config.ServiceAccountToken.IsNull() {
		serviceAccountToken = config.ServiceAccountToken.ValueString()
	}
	if !config.Account.IsNull() {
		account = config.Account.ValueString()
	}

	// This is not handled by setting Required to true because Terraform does not handle
	// multiple required attributes well. If only one is set in the provider configuration,
	// the other one is prompted for, but Terraform then forgets the value for the one that
	// is defined in the code. This confusing user-experience can be avoided by handling the
	// requirement of one of the attributes manually.
	if serviceAccountToken != "" || account != "" {
		if connectToken != "" || connectHost != "" {
			resp.Diagnostics.AddError("Config conflict", "Either Connect credentials (\"connect_token\" and \"connect_url\") or \"service_account_token\" or \"account\" can be set. Multiple are set. Only one credential must be set.")
		}
		if serviceAccountToken != "" && account != "" {
			resp.Diagnostics.AddError("Config conflict", "\"service_account_token\" and \"account\" are set. Please use only one of them.")
		}
	}

	// Fail instead of silently deleting items the user asked to archive.
	if config.ArchiveOnDestroy.ValueBool() && connectHost != "" && connectToken != "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("archive_on_destroy"),
			"archive_on_destroy is not supported with 1Password Connect",
			"1Password Connect can't archive items. Use \"service_account_token\" or \"account\" instead, or remove \"archive_on_destroy\".",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	// Example client configuration for data sources and resources
	providerUserAgent := fmt.Sprintf("terraform-provider-onepassword/%s", p.version)
	client, err := onepassword.NewClient(ctx, onepassword.ClientConfig{
		ConnectHost:         connectHost,
		ConnectToken:        connectToken,
		ServiceAccountToken: serviceAccountToken,
		Account:             account,
		ArchiveOnDestroy:    config.ArchiveOnDestroy.ValueBool(),
		ProviderUserAgent:   providerUserAgent,
	})
	if err != nil {
		resp.Diagnostics.AddError("Client init failure", fmt.Sprintf("Client failed to initialize, got error: %s", err))
		return
	}

	resp.DataSourceData = client
	resp.ResourceData = client
	resp.EphemeralResourceData = client
}

func (p *OnePasswordProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewOnePasswordItemResource,
	}
}

func (p *OnePasswordProvider) EphemeralResources(ctx context.Context) []func() ephemeral.EphemeralResource {
	return []func() ephemeral.EphemeralResource{
		NewOnePasswordItemEphemeral,
	}
}

func (p *OnePasswordProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewOnePasswordItemDataSource,
		NewOnePasswordVaultDataSource,
		NewOnePasswordEnvironmentDataSource,
	}
}

func (p *OnePasswordProvider) Functions(ctx context.Context) []func() function.Function {
	return []func() function.Function{}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &OnePasswordProvider{
			version: version,
		}
	}
}
