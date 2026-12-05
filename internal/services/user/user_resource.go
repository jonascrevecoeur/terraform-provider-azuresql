package user

import (
	"context"
	"fmt"

	"terraform-provider-azuresql/internal/docu"
	"terraform-provider-azuresql/internal/logging"
	"terraform-provider-azuresql/internal/sql"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure the implementation satisfies the expected interfaces.
/*var (
	_ resource.Resource                = &Resource{}
	_ resource.ResourceWithConfigure   = &Resource{}
	_ resource.ResourceWithImportState = &Resource{}
)*/

func NewUserResource() resource.Resource {
	return &UserResource{}
}

type UserResource struct {
	ConnectionCache *sql.ConnectionCache
}

func (r *UserResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

type replaceIfSetOrChanged struct{}

func (m replaceIfSetOrChanged) Description(ctx context.Context) string {
	return "Setting or changing entraid_identifier forces replacement."
}

func (m replaceIfSetOrChanged) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m replaceIfSetOrChanged) PlanModifyString(
	ctx context.Context,
	req planmodifier.StringRequest,
	resp *planmodifier.StringResponse,
) {
	if req.StateValue.IsUnknown() || req.StateValue.IsNull() {
		return
	}

	// A value that is only known after apply may differ from the current one.
	if req.PlanValue.IsUnknown() {
		resp.RequiresReplace = true
		return
	}

	if req.PlanValue.IsNull() {
		return
	}

	if !req.PlanValue.Equal(req.StateValue) {
		resp.RequiresReplace = true
	}
}

func (r *UserResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: fmt.Sprintf("SQL database or server user. %s", docu.Supported(true, true, true, true)),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Unique identifier for terraform used to import the resource.",
			},
			"database": schema.StringAttribute{
				Optional:    true,
				Description: docu.FieldDatabase("user", true, true),
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.ExactlyOneOf(path.Expressions{
						path.MatchRoot("server"),
					}...),
				},
			},
			"server": schema.StringAttribute{
				Optional:    true,
				Description: "Id of the server where the user should be created test. `database` or server should be specified.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the user",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"password": schema.StringAttribute{
				Optional:    true,
				Description: "Password for the user, if it is a DB-scoped user with a password (`DBSQLLogin`). Changing it updates the password in place. The password can't be read from the database, so after an import the configured password is applied on the next apply.",
				Sensitive:   true,
			},
			"principal_id": schema.Int64Attribute{
				Computed:    true,
				Description: "Principal ID of the user in the database.",
			},
			"authentication": schema.StringAttribute{
				Required:    true,
				Description: "The user authentication mode. Possible values are `AzureAD`, `SQLLogin`, `DBSQLLogin`, or `WithoutLogin`.",
				Validators: []validator.String{
					stringvalidator.OneOf([]string{"AzureAD", "SQLLogin", "DBSQLLogin", "WithoutLogin"}...),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"type": schema.StringAttribute{
				Computed:    true,
				Description: "Type of the user in the database. Possible types are TODO.",
			},
			"login": schema.StringAttribute{
				Optional:    true,
				Description: "Id of the server where the user should be created. database or server should be specified.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"entraid_identifier": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					replaceIfSetOrChanged{},
				},
			},
			"default_schema": schema.StringAttribute{
				Optional:    true,
				Description: "ID of the azuresql_schema used as the user's default schema. Defaults to `dbo` when not set.",
			},
			"sid": schema.StringAttribute{
				Computed: true,
			},
		},
	}
}

func (r UserResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	ctx = logging.WithDiagnostics(ctx, &resp.Diagnostics)

	var data UserResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !data.Login.IsNull() && data.Authentication.ValueString() != "SQLLogin" {
		logging.AddAttributeError(ctx, path.Root("login"), "Invalid attribute configuration",
			"login is only allowed when authentication equals `SQLLogin`")
		return
	}

	if data.Login.IsNull() && data.Authentication.ValueString() == "SQLLogin" {
		logging.AddAttributeError(ctx, path.Root("login"), "Invalid attribute configuration",
			"login is required when authentication equals `SQLLogin`")
		return
	}

	if data.Database.IsNull() && data.Authentication.ValueString() == "DBSQLLogin" {
		logging.AddAttributeError(ctx, path.Root("login"), "Invalid attribute configuration",
			"database is required when authentication equals `DBSQLLogin`")
		return
	}

	if data.Password.IsNull() && data.Authentication.ValueString() == "DBSQLLogin" {
		logging.AddAttributeError(ctx, path.Root("login"), "Invalid attribute configuration",
			"password is required when authentication equals `DBSQLLogin`")
		return
	}

	if !data.Password.IsNull() && data.Authentication.ValueString() != "DBSQLLogin" {
		logging.AddAttributeError(ctx, path.Root("login"), "Invalid attribute configuration",
			"password is only supported when authentication equals `DBSQLLogin`")
		return
	}

	if !data.DefaultSchema.IsNull() && data.Database.IsNull() {
		logging.AddAttributeError(ctx, path.Root("default_schema"), "Invalid attribute configuration",
			"default_schema requires a database user")
	}
}

func (r *UserResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	ctx = logging.WithDiagnostics(ctx, &resp.Diagnostics)

	var plan UserResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := plan.Name.ValueString()
	password := plan.Password.ValueString()
	server := plan.Server.ValueString()
	database := plan.Database.ValueString()
	connection := r.ConnectionCache.Connect_server_or_database(ctx, server, database, true)
	tflog.Debug(ctx, fmt.Sprintf("Status %d", connection.ConnectionResourceStatus))
	if logging.HasError(ctx) {
		return
	}

	if connection.IsServerConnection && (connection.Provider == "synapse" || connection.Provider == "synapsededicated") {
		logging.AddError(ctx, "Invalid config", "In Synapse users cannot be created at server level. Try creating a database user instead.")
		return
	}

	authentication := plan.Authentication.ValueString()

	if authentication == "DBSQLLogin" && (connection.Provider == "synapse" || connection.Provider == "synapsededicated") {
		logging.AddError(ctx, "Invalid config", "Database password authentication (`DBSQLLogin`) is not supported for Synapse. Please use `SQLLogin` in combination with an `azuresql_login` resource instead.")
		return
	}

	login := plan.Login.ValueString()

	entraid_identifier := plan.EntraIDIdentifier.ValueString()

	if authentication != "AzureAD" && connection.Provider == "fabric" {
		logging.AddError(ctx, "Invalid config", fmt.Sprintf("Fabric doesn't support `Authentication=%s`. The only suppored value is `Authentication='AzureAD'`.", authentication))
		return
	}

	if authentication != "AzureAD" && entraid_identifier != "" {
		logging.AddError(ctx, "Invalid config", "EntraIDIdentifier can only be set when Authentication=AzureAD")
		return
	}

	if connection.Provider != "sqlserver" && entraid_identifier != "" {
		logging.AddError(ctx, "Invalid config", "EntraIDIdentifier is only supported in SQLServer")
		return
	}

	user := sql.CreateUser(ctx, connection, name, password, authentication, login, entraid_identifier)

	if logging.HasError(ctx) {
		if user.Id != "" {
			logging.AddError(
				ctx,
				"User assignment already exists",
				fmt.Sprintf("You can import this resource using `terraform import azuresql_user.<name> %s", user.Id))
		}
		return
	}

	plan.Id = types.StringValue(user.Id)
	plan.PrincipalId = types.Int64Value(user.PrincipalId)
	plan.Type = types.StringValue(user.Type)
	plan.Sid = types.StringValue(user.Sid)
	// dbo is already the server-side default for newly created users, so only act
	// when the user explicitly configured a default_schema. Leave it null in state
	// otherwise, rather than filling in the resolved (dbo) schema id.
	if !plan.DefaultSchema.IsNull() {
		sql.SetUserDefaultSchema(ctx, connection, user.Name, plan.DefaultSchema.ValueString())
		if logging.HasError(ctx) {
			return
		}
		user = sql.GetUserFromPrincipalId(ctx, connection, user.PrincipalId)
		if logging.HasError(ctx) {
			return
		}
		plan.DefaultSchema = r.defaultSchemaState(ctx, connection, user.DefaultSchema)
		if logging.HasError(ctx) {
			return
		}
	}

	if plan.EntraIDIdentifier.IsUnknown() {
		plan.EntraIDIdentifier = types.StringNull()
	}

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *UserResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	ctx = logging.WithDiagnostics(ctx, &resp.Diagnostics)

	var state UserResourceModel

	// Read input configured in data block
	resp.Diagnostics.Append(
		req.State.Get(ctx, &state)...,
	)

	server := state.Server.ValueString()
	database := state.Database.ValueString()
	connection := r.ConnectionCache.Connect_server_or_database(ctx, server, database, false)

	if logging.HasError(ctx) {
		return
	}

	if connection.ConnectionResourceStatus == sql.ConnectionResourceStatusNotFound {
		resp.State.RemoveResource(ctx)
		return
	}

	var user sql.User
	if state.PrincipalId.IsNull() && state.Name.IsNull() {
		logging.AddError(ctx, "Unable to read azuresql_user", "Cannot read user when both id and name are unknown")
		return
	} else if state.PrincipalId.IsNull() {
		// if both name and principalId are available prefer principalId
		user = sql.GetUserFromName(ctx, connection, state.Name.ValueString())
	} else {
		user = sql.GetUserFromPrincipalId(ctx, connection, state.PrincipalId.ValueInt64())
	}

	if logging.HasError(ctx) {
		return
	}

	if user.Id == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	state.PrincipalId = types.Int64Value(user.PrincipalId)
	state.Name = types.StringValue(user.Name)
	state.Type = types.StringValue(user.Type)
	state.Authentication = types.StringValue(user.Authentication)
	state.Sid = types.StringValue(user.Sid)
	// Only refresh default_schema when it was previously configured. Otherwise leave it
	// null so a user relying on the implicit dbo default doesn't get it filled into state.
	if !state.DefaultSchema.IsNull() {
		state.DefaultSchema = r.defaultSchemaState(ctx, connection, user.DefaultSchema)
		if logging.HasError(ctx) {
			return
		}
	}

	state.Id = types.StringValue(user.Id)

	if user.Authentication == "AzureAD" && connection.Provider == "sqlserver" {
		state.EntraIDIdentifier = types.StringValue(sql.GetEntraIDIdentifierFromPrincipalId(ctx, connection, user.PrincipalId))
		if logging.HasError(ctx) {
			return
		}
	}

	diags := resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *UserResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {

	if req.ProviderData == nil {
		return
	}

	cache, ok := req.ProviderData.(*sql.ConnectionCache)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *sql.Server, got: %T.", req.ProviderData),
		)

		return
	}

	r.ConnectionCache = cache
}

func (r *UserResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	ctx = logging.WithDiagnostics(ctx, &resp.Diagnostics)

	var state, plan UserResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	connection := r.ConnectionCache.Connect(ctx, state.Database.ValueString(), false, true)
	if logging.HasError(ctx) {
		return
	}

	user := sql.GetUserFromPrincipalId(ctx, connection, state.PrincipalId.ValueInt64())
	if logging.HasError(ctx) {
		return
	}
	if user.Id == "" {
		logging.AddError(ctx, "Updating azuresql_user failed",
			fmt.Sprintf("User %s no longer exists in the database", state.Name.ValueString()))
		return
	}

	if plan.DefaultSchema.IsNull() {
		sql.SetUserDefaultSchemaName(ctx, connection, user.Name, "dbo")
		if logging.HasError(ctx) {
			return
		}
		// Not configured: keep it null in state rather than filling in the resolved dbo schema id.
		state.DefaultSchema = types.StringNull()
	} else {
		sql.SetUserDefaultSchema(ctx, connection, user.Name, plan.DefaultSchema.ValueString())
		if logging.HasError(ctx) {
			return
		}
		user = sql.GetUserFromPrincipalId(ctx, connection, state.PrincipalId.ValueInt64())
		if logging.HasError(ctx) {
			return
		}
		state.DefaultSchema = r.defaultSchemaState(ctx, connection, user.DefaultSchema)
		if logging.HasError(ctx) {
			return
		}
	}

	if !plan.Password.IsNull() && !plan.Password.Equal(state.Password) {
		// Also covers a freshly imported user, whose password is null in state.
		sql.SetUserPassword(ctx, connection, user.Name, plan.Password.ValueString())
		if logging.HasError(ctx) {
			return
		}
	}
	state.Password = plan.Password

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *UserResource) defaultSchemaState(ctx context.Context, connection sql.Connection, name string) types.String {
	if name == "" || connection.IsServerConnection {
		return types.StringNull()
	}

	schema := sql.GetSchemaFromName(ctx, connection, name, true)
	if logging.HasError(ctx) {
		return types.StringNull()
	}

	return types.StringValue(schema.Id)
}

func (r *UserResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	ctx = logging.WithDiagnostics(ctx, &resp.Diagnostics)

	var state UserResourceModel

	// Read input configured in data block
	resp.Diagnostics.Append(
		req.State.Get(ctx, &state)...,
	)

	server := state.Server.ValueString()
	database := state.Database.ValueString()
	connection := r.ConnectionCache.Connect_server_or_database(ctx, server, database, false)

	if logging.HasError(ctx) {
		return
	}

	if connection.ConnectionResourceStatus == sql.ConnectionResourceStatusNotFound {
		return
	}

	sql.DropUser(ctx, connection, state.PrincipalId.ValueInt64())

	if logging.HasError(ctx) {
		resp.Diagnostics.AddError("Dropping user failed", fmt.Sprintf("Dropping user %s failed", state.Name.ValueString()))
	}
}

func (r *UserResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {

	ctx = logging.WithDiagnostics(ctx, &resp.Diagnostics)

	user := sql.ParseUserId(ctx, req.ID)

	if logging.HasError(ctx) {
		return
	}

	connection := sql.ParseConnectionId(ctx, user.Connection)

	if logging.HasError(ctx) {
		return
	}

	connection = r.ConnectionCache.Connect(ctx, connection.ConnectionId, connection.IsServerConnection, true)

	if logging.HasError(ctx) {
		return
	}

	user = sql.GetUserFromId(ctx, connection, req.ID, true)

	if logging.HasError(ctx) {
		return
	}

	state := UserResourceModel{
		Id:             types.StringValue(user.Id),
		Name:           types.StringValue(user.Name),
		PrincipalId:    types.Int64Value(user.PrincipalId),
		Authentication: types.StringValue(user.Authentication),
		Type:           types.StringValue(user.Type),
	}

	if user.Authentication == "AzureAD" && connection.Provider == "sqlserver" {
		state.EntraIDIdentifier = types.StringValue(sql.GetEntraIDIdentifierFromPrincipalId(ctx, connection, user.PrincipalId))

		if logging.HasError(ctx) {
			return
		}
	}

	if user.Login != "" {
		state.Login = types.StringValue(user.Login)
	}

	if connection.IsServerConnection {
		state.Server = types.StringValue(user.Connection)
	} else {
		state.Database = types.StringValue(user.Connection)
		state.DefaultSchema = r.defaultSchemaState(ctx, connection, user.DefaultSchema)
		if logging.HasError(ctx) {
			return
		}
	}

	diags := resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}
