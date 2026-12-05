package role_test

import (
	"context"
	"testing"

	"terraform-provider-azuresql/internal/services/role"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ModifyPlan must not connect to the server (issue #237). The resource is never configured,
// so its ConnectionCache is nil and any connection attempt panics.
func TestRoleModifyPlanDoesNotConnect(t *testing.T) {
	tests := []struct {
		name           string
		database       string
		server         string
		requireReplace bool
	}{
		{"synapse database", "synapse::server:1433:db", "", true},
		{"synapsededicated database", "synapsededicated::server:1433:db", "", true},
		{"sqlserver database", "sqlserver::server:1433:db", "", false},
		{"fabric database", "fabric::server:1443:db", "", false},
		{"synapse server", "", "synapse::server:1433", true},
		{"sqlserver server", "", "sqlserver::server:1433", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			r := role.NewRoleResource()

			var schemaResp resource.SchemaResponse
			r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)

			connectionId := tt.database
			database, server := types.StringNull(), types.StringNull()
			if tt.server != "" {
				connectionId = tt.server
				server = types.StringValue(tt.server)
			} else {
				database = types.StringValue(tt.database)
			}

			model := func(owner string) role.RoleResourceModel {
				return role.RoleResourceModel{
					Id:          types.StringValue(connectionId + "/role/7"),
					Database:    database,
					Server:      server,
					Name:        types.StringValue("example"),
					PrincipalId: types.Int64Value(7),
					Owner:       types.StringValue(owner),
				}
			}

			state := tfsdk.State{Schema: schemaResp.Schema}
			if diags := state.Set(ctx, model(connectionId+"/role/1")); diags.HasError() {
				t.Fatal(diags)
			}
			plan := tfsdk.Plan{Schema: schemaResp.Schema}
			if diags := plan.Set(ctx, model(connectionId+"/role/2")); diags.HasError() {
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
