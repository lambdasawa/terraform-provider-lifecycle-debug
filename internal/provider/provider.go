// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Ensure LifecycleDebugProvider satisfies various provider interfaces.
var _ provider.Provider = &LifecycleDebugProvider{}
var _ provider.ProviderWithFunctions = &LifecycleDebugProvider{}
var _ provider.ProviderWithEphemeralResources = &LifecycleDebugProvider{}

// LifecycleDebugProvider defines the provider implementation.
type LifecycleDebugProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

func (p *LifecycleDebugProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	done := logLifecycle("LifecycleDebugProvider.Metadata")
	defer done()

	resp.TypeName = "lifecycle-debug"
	resp.Version = p.version
}

func (p *LifecycleDebugProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	done := logLifecycle("LifecycleDebugProvider.Schema")
	defer done()

	resp.Schema = schema.Schema{}
}

func (p *LifecycleDebugProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	done := logLifecycle("LifecycleDebugProvider.Configure")
	defer done()

	// Example client configuration for data sources and resources
	client := http.DefaultClient
	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *LifecycleDebugProvider) Resources(ctx context.Context) []func() resource.Resource {
	done := logLifecycle("LifecycleDebugProvider.Resources")
	defer done()

	return []func() resource.Resource{
		NewLifecycleDebugResource,
	}
}

func (p *LifecycleDebugProvider) EphemeralResources(ctx context.Context) []func() ephemeral.EphemeralResource {
	done := logLifecycle("LifecycleDebugProvider.EphemeralResources")
	defer done()

	return []func() ephemeral.EphemeralResource{}
}

func (p *LifecycleDebugProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	done := logLifecycle("LifecycleDebugProvider.DataSources")
	defer done()

	return []func() datasource.DataSource{}
}

func (p *LifecycleDebugProvider) Functions(ctx context.Context) []func() function.Function {
	done := logLifecycle("LifecycleDebugProvider.Functions")
	defer done()

	return []func() function.Function{}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &LifecycleDebugProvider{
			version: version,
		}
	}
}
