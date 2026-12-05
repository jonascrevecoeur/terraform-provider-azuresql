package user_test

import (
	"fmt"
	"os"
	"regexp"
	"terraform-provider-azuresql/internal/acceptance"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

type UserResource struct{}

func TestAccSQLServerCreateUserWithoutLogin(t *testing.T) {
	acceptance.PreCheck(t)
	data := acceptance.BuildTestData(t)
	r := UserResource{}
	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				// use a dynamic configuration with the random name from above
				Config:                   r.basic_server(data.SQLServer_connection, data.RandomString, "WithoutLogin"),
				ProtoV6ProviderFactories: acceptance.TestAccProtoV6ProviderFactories,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("azuresql_user.test", "type", "SQL user"),
				),
			},
			{
				Config:                   r.basic_server(data.SQLServer_connection, data.RandomString, "WithoutLogin"),
				ProtoV6ProviderFactories: acceptance.TestAccProtoV6ProviderFactories,
				ResourceName:             "azuresql_user.test",
				ImportState:              true,
				ImportStateVerify:        true,
			},
		},
	})
}

func TestAccSQLDatabaseCreateUserWithDefaultSchema(t *testing.T) {
	acceptance.PreCheck(t)
	data := acceptance.BuildTestData(t)
	r := UserResource{}
	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:                   r.database_with_default_schema(data.SQLDatabase_connection, data.RandomString, false),
				ProtoV6ProviderFactories: acceptance.TestAccProtoV6ProviderFactories,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("azuresql_user.test", "default_schema", "azuresql_schema.test", "id"),
				),
			},
			{
				Config:                   r.database_with_default_schema(data.SQLDatabase_connection, data.RandomString, true),
				ProtoV6ProviderFactories: acceptance.TestAccProtoV6ProviderFactories,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("azuresql_user.test", "default_schema", "data.azuresql_schema.dbo", "id"),
				),
			},
			{
				Config:                   r.database_with_default_schema(data.SQLDatabase_connection, data.RandomString, true),
				ProtoV6ProviderFactories: acceptance.TestAccProtoV6ProviderFactories,
				ResourceName:             "azuresql_user.test",
				ImportState:              true,
				ImportStateVerify:        true,
			},
		},
	})
}

func TestAccUseEnvironmentCredentials(t *testing.T) {
	t.Setenv("AZURE_CLIENT_SECRET", os.Getenv("AZURE_CLIENT_SECRET_OPT"))
	t.Setenv("AZURE_CLIENT_ID", os.Getenv("AZURE_CLIENT_ID_OPT"))
	acceptance.PreCheck(t)
	data := acceptance.BuildTestData(t)
	r := UserResource{}
	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:                   r.basic_database(data.SQLDatabase_connection, data.RandomString, "WithoutLogin"),
				ProtoV6ProviderFactories: acceptance.TestAccProtoV6ProviderFactories,
			},
		},
	})
}

func TestAccSQLServerCreateUserWithLogin(t *testing.T) {
	acceptance.PreCheck(t)
	data := acceptance.BuildTestData(t)
	r := UserResource{}
	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				// use a dynamic configuration with the random name from above
				Config:                   r.server_with_login(data.SQLServer_connection, data.RandomString),
				ProtoV6ProviderFactories: acceptance.TestAccProtoV6ProviderFactories,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("azuresql_user.test", "type", "SQL user"),
				),
			},
		},
	})
}

func TestAccSynapseServerCreateUserWithLogin(t *testing.T) {
	acceptance.PreCheck(t)
	data := acceptance.BuildTestData(t)
	r := UserResource{}
	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				// use a dynamic configuration with the random name from above
				Config:                   r.database_with_login(data.SQLServer_connection, data.SQLDatabase_connection, data.RandomString),
				ProtoV6ProviderFactories: acceptance.TestAccProtoV6ProviderFactories,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("azuresql_user.test", "type", "SQL user"),
				),
			},
		},
	})
}

func TestAccSQLServerCreateADGroup(t *testing.T) {
	acceptance.PreCheck(t)
	data := acceptance.BuildTestData(t)
	r := UserResource{}
	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:                   r.basic_server(data.SQLServer_connection, os.Getenv("AZURE_AD_GROUP"), "AzureAD"),
				ProtoV6ProviderFactories: acceptance.TestAccProtoV6ProviderFactories,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("azuresql_user.test", "type", "AD group"),
				),
			},
		},
	})
}

func TestAccFabricServerCreateADGroup(t *testing.T) {
	acceptance.PreCheck(t)
	data := acceptance.BuildTestData(t)
	r := UserResource{}
	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:                   r.basic_server(data.FabricServer_connection, os.Getenv("AZURE_AD_GROUP"), "AzureAD"),
				ProtoV6ProviderFactories: acceptance.TestAccProtoV6ProviderFactories,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("azuresql_user.test", "type", "AD group"),
				),
			},
		},
	})
}

func TestAccFabricDatabaseCreateADGroup(t *testing.T) {
	acceptance.PreCheck(t)
	data := acceptance.BuildTestData(t)
	r := UserResource{}
	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:                   r.basic_database(data.FabricDatabase_connection, os.Getenv("AZURE_AD_GROUP"), "AzureAD"),
				ProtoV6ProviderFactories: acceptance.TestAccProtoV6ProviderFactories,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("azuresql_user.test", "type", "AD group"),
				),
			},
		},
	})
}

func TestAccSQLDatabaseCreateADGroup(t *testing.T) {
	acceptance.PreCheck(t)
	data := acceptance.BuildTestData(t)
	r := UserResource{}
	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:                   r.basic_database(data.SQLDatabase_connection, os.Getenv("AZURE_AD_GROUP"), "AzureAD"),
				ProtoV6ProviderFactories: acceptance.TestAccProtoV6ProviderFactories,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("azuresql_user.test", "type", "AD group"),
				),
			},
		},
	})
}

func TestAccSQLDatabaseCreateUserWithEntraIDIdentity(t *testing.T) {
	acceptance.PreCheck(t)
	data := acceptance.BuildTestData(t)
	r := UserResource{}
	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: r.entraid_identity_database(
					data.SQLDatabase_connection,
					"azuresql-sid",
					"11111111-1111-1111-1111-111111111111"),
				ProtoV6ProviderFactories: acceptance.TestAccProtoV6ProviderFactories,
			},
		},
	})
}

func TestAccSynapseServerCreateADGroup(t *testing.T) {
	acceptance.PreCheck(t)
	data := acceptance.BuildTestData(t)
	r := UserResource{}
	for _, connection := range []string{data.SynapseServer_connection, data.SynapseDedicatedServer_connection} {
		resource.Test(t, resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config:                   r.basic_server(connection, os.Getenv("AZURE_AD_GROUP"), "AzureAD"),
					ProtoV6ProviderFactories: acceptance.TestAccProtoV6ProviderFactories,
					ExpectError:              regexp.MustCompile("In Synapse users cannot be created at server level"),
				},
			},
		})
	}
}

func TestAccSynapseDatabaseCreateADGroup(t *testing.T) {
	acceptance.PreCheck(t)
	data := acceptance.BuildTestData(t)
	r := UserResource{}
	for _, connection := range []string{data.SynapseDatabase_connection, data.SynapseDedicatedDatabase_connection} {
		resource.Test(t, resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config:                   r.basic_database(connection, os.Getenv("AZURE_AD_GROUP"), "AzureAD"),
					ProtoV6ProviderFactories: acceptance.TestAccProtoV6ProviderFactories,
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("azuresql_user.test", "type", "AD group"),
					),
				},
			},
		})
	}
}

func TestAccSQLServerCannotCreateDuplicateUser(t *testing.T) {
	acceptance.PreCheck(t)
	data := acceptance.BuildTestData(t)
	r := UserResource{}
	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:                   r.basic_server_duplicate(data.SQLServer_connection, os.Getenv("AZURE_AD_GROUP"), "AzureAD"),
				ExpectError:              regexp.MustCompile("already exists"),
				ProtoV6ProviderFactories: acceptance.TestAccProtoV6ProviderFactories,
			},
		},
	})
}

func TestUseLoginFromWrongServer(t *testing.T) {
	acceptance.PreCheck(t)
	data := acceptance.BuildTestData(t)
	r := UserResource{}
	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:                   r.login_server_mismatch(data.SynapseServer_connection, data.SQLServer_connection, data.RandomString),
				ExpectError:              regexp.MustCompile("Login from .* is incompatible"),
				ProtoV6ProviderFactories: acceptance.TestAccProtoV6ProviderFactories,
			},
		},
	})
}

func TestAccDBSQLLogin(t *testing.T) {
	acceptance.PreCheck(t)
	data := acceptance.BuildTestData(t)
	r := UserResource{}

	connections := []string{
		data.SQLDatabase_connection,
	}

	for _, connection := range connections {
		print(fmt.Sprintf("\n\nRunning test for connection %s\n\n", connection))
		resource.Test(t, resource.TestCase{
			Steps: []resource.TestStep{
				{
					Config:                   r.user_with_database_login(connection, data.RandomString),
					ProtoV6ProviderFactories: acceptance.TestAccProtoV6ProviderFactories,
				},
			},
		})
	}
}

func TestAccDBSQLLoginImportPassword(t *testing.T) {
	acceptance.PreCheck(t)
	data := acceptance.BuildTestData(t)
	r := UserResource{}

	var userId string
	captureId := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["azuresql_user.test"]
		if !ok {
			return fmt.Errorf("azuresql_user.test not found in state")
		}
		userId = rs.Primary.ID
		return nil
	}
	// userId is only known once step 1 ran, so compare against it at check time.
	checkNotRecreated := resource.TestCheckResourceAttrWith("azuresql_user.test", "id", func(id string) error {
		if id != userId {
			return fmt.Errorf("user was recreated: id changed from %s to %s", userId, id)
		}
		return nil
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acceptance.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: r.user_with_database_login_password(data.SQLDatabase_connection, data.RandomString, "Difficultpassword12!abc13!!"),
				Check:  captureId,
			},
			{
				// Forget the user without dropping it, so it can be imported again.
				Config: r.user_removed_from_state(),
			},
			{
				// Import with a different password than the user was created with.
				Config:             r.user_with_database_login_password(data.SQLDatabase_connection, data.RandomString, "Otherpassword12!abc13!!"),
				ResourceName:       "azuresql_user.test",
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateIdFunc:  func(*terraform.State) (string, error) { return userId, nil },
			},
			{
				// The imported state has no password: adopting it must be an in-place update
				// that applies the configured password, not a replacement.
				Config: r.user_with_database_login_password(data.SQLDatabase_connection, data.RandomString, "Otherpassword12!abc13!!"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("azuresql_user.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("azuresql_user.test", "password", "Otherpassword12!abc13!!"),
					checkNotRecreated,
				),
			},
			{
				// Changing the password, including to a value with a quote, is also in place.
				Config: r.user_with_database_login_password(data.SQLDatabase_connection, data.RandomString, "Third'password12!abc13!!"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("azuresql_user.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: checkNotRecreated,
			},
			{
				Config:   r.user_with_database_login_password(data.SQLDatabase_connection, data.RandomString, "Third'password12!abc13!!"),
				PlanOnly: true,
			},
		},
	})
}

func (r UserResource) basic_server(connection string, username string, authentication string) string {
	template := r.template()

	return fmt.Sprintf(
		`
		%[1]s

		resource "azuresql_user" "test" {
			server  	   = "%[2]s"
			name           = "%[3]s"
			authentication = "%[4]s"
		}
		`, template, connection, username, authentication)
}

func (r UserResource) basic_database(connection string, username string, authentication string) string {
	template := r.template()

	return fmt.Sprintf(
		`
		%[1]s

		resource "azuresql_user" "test" {
			database  	   = "%[2]s"
			name           = "%[3]s"
			authentication = "%[4]s"
		}
		`, template, connection, username, authentication)
}

func (r UserResource) database_with_default_schema(connection string, random string, useDbo bool) string {
	defaultSchema := "azuresql_schema.test.id"
	if useDbo {
		defaultSchema = "data.azuresql_schema.dbo.id"
	}

	return fmt.Sprintf(
		`
		%[1]s

		resource "azuresql_schema" "test" {
			database = "%[2]s"
			name     = "schema_%[3]s"
		}

		data "azuresql_schema" "dbo" {
			database = "%[2]s"
			name     = "dbo"
		}

		resource "azuresql_user" "test" {
			database       = "%[2]s"
			name           = "user_default_schema_%[3]s"
			authentication = "WithoutLogin"
			default_schema = %[4]s
		}
		`, r.template(), connection, random, defaultSchema)
}

func (r UserResource) entraid_identity_database(connection string, username string, entraid_identifier string) string {
	template := r.template()

	return fmt.Sprintf(
		`
		%[1]s

		resource "azuresql_user" "test" {
			database  	   		= "%[2]s"
			name           		= "%[3]s"
			entraid_identifier 	= "%[4]s"
			authentication 		= "AzureAD"
		}
		`, template, connection, username, entraid_identifier)
}

func (r UserResource) basic_server_duplicate(connection string, username string, authentication string) string {
	template := r.template()

	return fmt.Sprintf(
		`
		%[1]s

		resource "azuresql_user" "test" {
			server         = "%[2]s"
			name           = "%[3]s"
			authentication = "%[4]s"
		}

		resource "azuresql_user" "test2" {
			server         = "%[2]s"
			name           = "%[3]s"
			authentication = "%[4]s"
		}
		`, template, connection, username, authentication)
}

func (r UserResource) server_with_login(connection string, random string) string {
	template := r.template()

	return fmt.Sprintf(
		`
		%[1]s

		resource "azuresql_login" "test" {
			server 	= "%[2]s" 
			name 	= "login_%[3]s"
		}

		resource "azuresql_user" "test" {
			server         = "%[2]s"
			name           = "user_%[3]s"
			authentication = "SQLLogin"
			login		   = azuresql_login.test.id
		}

		`, template, connection, random)
}

func (r UserResource) user_with_database_login(connection string, name string) string {
	return r.user_with_database_login_password(connection, name, "Difficultpassword12!abc13!!")
}

func (r UserResource) user_with_database_login_password(connection string, name string, password string) string {
	return fmt.Sprintf(
		`
		%[1]s

		resource "azuresql_user" "test" {
			database 		= "%[2]s"
			name           	= "user_database_login_%[3]s"
			authentication 	= "DBSQLLogin"
			password 		= "%[4]s"
		}
		`, r.template(), connection, name, password)
}

func (r UserResource) user_removed_from_state() string {
	return fmt.Sprintf(
		`
		%[1]s

		removed {
			from = azuresql_user.test
			lifecycle {
				destroy = false
			}
		}
		`, r.template())
}

func (r UserResource) database_with_login(server string, database string, random string) string {
	template := r.template()

	return fmt.Sprintf(
		`
		%[1]s

		resource "azuresql_login" "test" {
			server = "%[2]s"
			name   = "login_%[3]s"
		}

		resource "azuresql_user" "test" {
			database        = "%[4]s"
			name           	= "user_%[3]s"
			authentication 	= "SQLLogin"
			login		   	= azuresql_login.test.id
		}

		`, template, server, random, database)
}

func (r UserResource) login_server_mismatch(server1 string, server2 string, user string) string {
	template := r.template()
	return fmt.Sprintf(
		`
		%[1]s

		resource "azuresql_login" "test" {
			server = "%[2]s"
			name   = "login_%[4]s"
		}

		resource "azuresql_user" "test" {
			server        = "%[3]s"
			name           	= "user_%[4]s"
			authentication 	= "SQLLogin"
			login		   	= azuresql_login.test.id
		}

		`, template, server1, server2, user)
}

func (r UserResource) template() string {
	return fmt.Sprintf(`
		provider "azuresql" {
			check_database_exists = false
		}
	`)
}
