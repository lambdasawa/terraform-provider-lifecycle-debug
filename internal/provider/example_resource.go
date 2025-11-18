// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &LifecycleDebugResource{}
var _ resource.ResourceWithImportState = &LifecycleDebugResource{}

func NewLifecycleDebugResource() resource.Resource {
	return &LifecycleDebugResource{}
}

// LifecycleDebugResource defines the resource implementation.
type LifecycleDebugResource struct {
	client *http.Client
}

// LifecycleDebugResourceModel describes the resource data model.
type LifecycleDebugResourceModel struct {
	Id         types.String `tfsdk:"id"`
	LogCommand types.String `tfsdk:"log_command"`
}

func (r *LifecycleDebugResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	done := logLifecycle("LifecycleDebugResource.Metadata")
	defer done()

	resp.TypeName = "lifecycle-debug"
}

func (r *LifecycleDebugResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	done := logLifecycle("LifecycleDebugResource.Schema")
	defer done()

	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "Lifecycle debug resource",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Lifecycle debug identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"log_command": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Command to receive lifecycle debug logs via stdin for this resource",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *LifecycleDebugResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	done := logLifecycle("LifecycleDebugResource.Configure")
	defer done()

	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*http.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *http.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

func (r *LifecycleDebugResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data LifecycleDebugResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	updateLogCommand(data)

	done := logLifecycle("LifecycleDebugResource.Create")
	defer done()

	// If applicable, this is a great opportunity to initialize any necessary
	// provider client data and make a call using it.
	// httpResp, err := r.client.Do(httpReq)
	// if err != nil {
	//     resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create lifecycle-debug resource, got error: %s", err))
	//     return
	// }

	// For the purposes of this lifecycle-debug code, hardcoding a response value to
	// save into the Terraform state.
	data.Id = types.StringValue("lifecycle-debug-id")

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *LifecycleDebugResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data LifecycleDebugResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	updateLogCommand(data)

	done := logLifecycle("LifecycleDebugResource.Read")
	defer done()

	// If applicable, this is a great opportunity to initialize any necessary
	// provider client data and make a call using it.
	// httpResp, err := r.client.Do(httpReq)
	// if err != nil {
	//     resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read lifecycle-debug resource, got error: %s", err))
	//     return
	// }

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *LifecycleDebugResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data LifecycleDebugResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	updateLogCommand(data)

	done := logLifecycle("LifecycleDebugResource.Update")
	defer done()

	// If applicable, this is a great opportunity to initialize any necessary
	// provider client data and make a call using it.
	// httpResp, err := r.client.Do(httpReq)
	// if err != nil {
	//     resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update lifecycle-debug resource, got error: %s", err))
	//     return
	// }

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *LifecycleDebugResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {

	var data LifecycleDebugResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	updateLogCommand(data)

	done := logLifecycle("LifecycleDebugResource.Delete")
	defer done()

	// If applicable, this is a great opportunity to initialize any necessary
	// provider client data and make a call using it.
	// httpResp, err := r.client.Do(httpReq)
	// if err != nil {
	//     resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete lifecycle-debug resource, got error: %s", err))
	//     return
	// }
}

func (r *LifecycleDebugResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	done := logLifecycle("LifecycleDebugResource.ImportState")
	defer done()

	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *LifecycleDebugResource) update(model LifecycleDebugResourceModel, name string) func() {
	if !model.LogCommand.IsNull() && !model.LogCommand.IsUnknown() {
		lifecycleLogCommand = model.LogCommand.ValueString()
	}

	return logLifecycleWithCommand(lifecycleLogCommand, name)
}
