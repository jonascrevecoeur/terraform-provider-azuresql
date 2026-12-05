package schema_test

import (
	"context"
	"testing"

	"terraform-provider-azuresql/internal/services/schema"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ModifyPlan must not connect to the server (issue #237). The resource is never configured,
// so its ConnectionCache is nil and any connection attempt panics.
func TestSchemaModifyPlanDoesNotConnect(t *testing.T) {
	tests := []struct {
		database       string
		requireReplace bool
	}{
		{"synapse::server:1433:db", true},
		{"sqlserver::server:1433:db", false},
		{"synapsededicated::server:1433:db", false},
		{"fabric::server:1443:db", false},
	}

	for _, tt := range tests {
		t.Run(tt.database, func(t *testing.T) {
			ctx := context.Background()
			r := schema.NewSchemaResource()

			var schemaResp resource.SchemaResponse
			r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)

			model := func(owner string) schema.SchemaResourceModel {
				return schema.SchemaResourceModel{
					Id:       types.StringValue(tt.database + "/schema/5"),
					Database: types.StringValue(tt.database),
					Name:     types.StringValue("example"),
					Owner:    types.StringValue(owner),
					SchemaId: types.Int64Value(5),
				}
			}

			state := tfsdk.State{Schema: schemaResp.Schema}
			if diags := state.Set(ctx, model(tt.database+"/role/1")); diags.HasError() {
				t.Fatal(diags)
			}
			plan := tfsdk.Plan{Schema: schemaResp.Schema}
			if diags := plan.Set(ctx, model(tt.database+"/role/2")); diags.HasError() {
				t.Fatal(diags)
			}

			resp := resource.ModifyPlanResponse{Plan: plan}
			r.(resource.ResourceWithModifyPlan).ModifyPlan(ctx, resource.ModifyPlanRequest{State: state, Plan: plan}, &resp)

			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if got := resp.RequiresReplace.Contains(path.Root("owner")); got != tt.requireReplace {
				t.Errorf("owner requires replace = %v, want %v", got, tt.requireReplace)
			}
		})
	}
}
