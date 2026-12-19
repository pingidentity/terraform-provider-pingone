// Copyright © 2026 Ping Identity Corporation

package davinci_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/pingidentity/pingone-go-client/pingone"
	"github.com/pingidentity/terraform-provider-pingone/internal/acctest"
	acctestlegacysdk "github.com/pingidentity/terraform-provider-pingone/internal/acctest/legacysdk"
	"github.com/pingidentity/terraform-provider-pingone/internal/acctest/service/base"
)

var (
	currentClientSecret     string
	currentClientSecretHash string
)

func TestAccDavinciApplicationSecret_RemovalDrift(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_davinci_application_secret.%s", resourceName)

	environmentName := acctest.ResourceNameGenEnvironment()

	licenseID := os.Getenv("PINGONE_LICENSE_ID")
	var environmentId string
	var id string

	var p1Client *pingone.APIClient
	var ctx = context.Background()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNewEnvironment(t)
			acctest.PreCheckNoBeta(t)

			p1Client = acctest.PreCheckTestClient(ctx, t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             davinciApplication_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// Configure
			{
				Config: davinciApplicationSecret_FirstRotateHCL(resourceName),
				Check:  davinciApplicationSecret_GetIDs(resourceFullName, &environmentId, &id),
			},
			{
				PreConfig: func() {
					davinciApplication_Delete(ctx, p1Client, t, environmentId, id)
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
			},
			// Test removal of the environment
			{
				Config: davinciApplicationSecret_NewEnvHCL(environmentName, licenseID, resourceName),
				Check:  davinciApplicationSecret_GetIDs(resourceFullName, &environmentId, &id),
			},
			{
				PreConfig: func() {
					base.Environment_RemovalDrift_PreConfig(ctx, p1Client, t, environmentId)
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccDavinciApplicationSecret_HashDrift(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_davinci_application_secret.%s", resourceName)
	parentFullName := fmt.Sprintf("pingone_davinci_application.%s", resourceName)
	config := davinciApplicationSecret_FirstRotateHCL(resourceName)

	var environmentID, applicationID string
	var externalHash, initialSiblingHash string

	var p1Client *pingone.APIClient
	ctx := context.Background()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			if os.Getenv("PINGONE_MOCK_SECRET_API_VERSION") != "v2" {
				t.Skip("requires PINGONE_MOCK_SECRET_API_VERSION=v2")
			}
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNoBeta(t)
			p1Client = acctest.PreCheckTestClient(ctx, t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             davinciApplication_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					davinciApplicationSecret_GetIDs(resourceFullName, &environmentID, &applicationID),
					resource.TestMatchResourceAttr(resourceFullName, "oauth.client_secret_hash", regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)),
					davinciApplicationKey_GetApplicationApiKey(parentFullName, nil, &initialSiblingHash),
					resource.TestMatchResourceAttr(parentFullName, "api_key.value_hash", regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)),
				),
			},
			{
				PreConfig: func() {
					environmentUUID, err := uuid.Parse(environmentID)
					if err != nil {
						t.Fatalf("invalid environment ID: %v", err)
					}
					response, _, err := p1Client.DaVinciApplicationsApi.RotateSecretByDavinciApplicationId(ctx, environmentUUID, applicationID).RequestBody(map[string]interface{}{}).Execute()
					if err != nil {
						t.Fatalf("failed to rotate the DaVinci application secret externally: %v", err)
					}
					if response == nil {
						t.Fatal("external DaVinci application secret rotation returned no response")
					}
					hash, ok := response.Oauth.GetClientSecretHashOk()
					if !ok || hash == nil || *hash == "" {
						t.Fatal("external DaVinci application secret rotation returned no client secret hash")
					}
					externalHash = *hash
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceFullName, plancheck.ResourceActionReplace)},
				},
			},
			{
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceFullName, plancheck.ResourceActionReplace)},
				},
			},
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrWith(resourceFullName, "oauth.client_secret_hash", func(value string) error {
						if value == externalHash {
							return fmt.Errorf("expected a new client secret hash different from the external rotation")
						}
						return nil
					}),
					resource.TestMatchResourceAttr(resourceFullName, "oauth.client_secret_hash", regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)),
					resource.TestCheckResourceAttrSet(resourceFullName, "oauth.client_secret"),
					resource.TestCheckResourceAttrWith(resourceFullName, "id", func(value string) error {
						if value != applicationID {
							return fmt.Errorf("expected parent application ID to be preserved")
						}
						return nil
					}),
					resource.TestCheckResourceAttrWith(parentFullName, "api_key.value_hash", func(value string) error {
						if value != initialSiblingHash {
							return fmt.Errorf("expected sibling API key hash to be preserved")
						}
						return nil
					}),
				),
			},
			{
				Config:   config,
				PlanOnly: true,
			},
		},
	})
}

func TestAccDavinciApplicationSecret_Rotate(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_davinci_application_secret.%s", resourceName)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             davinciApplication_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			{
				// Create the application
				Config: davinciApplicationSecret_ApplicationOnlyHCL(resourceName),
				Check:  davinciApplicationSecret_GetApplicationSecret(fmt.Sprintf("pingone_davinci_application.%s", resourceName), &currentClientSecret, &currentClientSecretHash),
			},
			{
				// Initial rotation on create
				Config: davinciApplicationSecret_FirstRotateHCL(resourceName),
				Check: resource.ComposeTestCheckFunc(
					davinciApplicationSecret_checkExpectedSecret(t, resourceName, true),
					davinciApplicationSecret_CheckComputedValues(resourceName),
					davinciApplicationSecret_GetApplicationSecret(resourceFullName, &currentClientSecret, &currentClientSecretHash),
				),
			},
			{
				// Expect no additional rotation
				Config: davinciApplicationSecret_FirstNoRotateHCL(resourceName),
				Check: resource.ComposeTestCheckFunc(
					davinciApplicationSecret_checkExpectedSecret(t, resourceName, false),
					davinciApplicationSecret_CheckComputedValues(resourceName),
					davinciApplicationSecret_GetApplicationSecret(resourceFullName, &currentClientSecret, &currentClientSecretHash),
				),
			},
			{
				// Expect rotation
				Config: davinciApplicationSecret_SecondRotateHCL(resourceName),
				Check: resource.ComposeTestCheckFunc(
					davinciApplicationSecret_checkExpectedSecret(t, resourceName, true),
					davinciApplicationSecret_CheckComputedValues(resourceName),
					davinciApplicationSecret_GetApplicationSecret(resourceFullName, &currentClientSecret, &currentClientSecretHash),
				),
			},
			{
				// Expect no additional rotation
				Config: davinciApplicationSecret_SecondNoRotateHCL(resourceName),
				Check: resource.ComposeTestCheckFunc(
					davinciApplicationSecret_checkExpectedSecret(t, resourceName, false),
					davinciApplicationSecret_CheckComputedValues(resourceName),
					davinciApplicationSecret_GetApplicationSecret(resourceFullName, &currentClientSecret, &currentClientSecretHash),
				),
			},
			{
				// Test importing the resource
				Config:       davinciApplicationSecret_SecondRotateHCL(resourceName),
				ResourceName: resourceFullName,
				ImportStateIdFunc: func() resource.ImportStateIdFunc {
					return func(s *terraform.State) (string, error) {
						rs, ok := s.RootModule().Resources[resourceFullName]
						if !ok {
							return "", fmt.Errorf("resource not found: %s", resourceFullName)
						}

						return fmt.Sprintf("%s/%s", rs.Primary.Attributes["environment_id"], rs.Primary.Attributes["id"]), nil
					}
				}(),
				ImportState:       true,
				ImportStateVerify: true,
				// The rotation trigger values are terraform-only, so they can't be imported
				ImportStateVerifyIgnore: []string{"rotation_trigger_values", "oauth.client_secret"},
			},
		},
	})
}

func TestAccDavinciApplicationSecret_NewEnv(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()

	environmentName := acctest.ResourceNameGenEnvironment()

	licenseID := os.Getenv("PINGONE_LICENSE_ID")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNewEnvironment(t)
			acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             davinciApplication_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			{
				Config: davinciApplicationSecret_NewEnvHCL(environmentName, licenseID, resourceName),
				Check:  davinciApplicationSecret_CheckComputedValues(resourceName),
			},
		},
	})
}

func TestAccDavinciApplicationSecret_BadParameters(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_davinci_application_secret.%s", resourceName)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             davinciApplication_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// Configure
			{
				Config: davinciApplicationSecret_FirstRotateHCL(resourceName),
			},
			// Errors
			{
				ResourceName: resourceFullName,
				ImportState:  true,
				ExpectError:  regexp.MustCompile(`Unexpected Import Identifier`),
			},
			{
				ResourceName:  resourceFullName,
				ImportStateId: "/",
				ImportState:   true,
				ExpectError:   regexp.MustCompile(`Unexpected Import Identifier`),
			},
			{
				ResourceName:  resourceFullName,
				ImportStateId: "badformat/badformat",
				ImportState:   true,
				ExpectError:   regexp.MustCompile(`Unexpected Import Identifier`),
			},
		},
	})
}

func davinciApplicationSecret_GetIDs(resourceName string, environmentId, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {

		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}
		if environmentId != nil {
			*environmentId = rs.Primary.Attributes["environment_id"]
		}
		if id != nil {
			*id = rs.Primary.Attributes["id"]
		}

		return nil
	}
}

func davinciApplicationSecret_GetApplicationSecret(resourceFullName string, clientSecret, clientSecretHash *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {

		rs, ok := s.RootModule().Resources[resourceFullName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceFullName)
		}
		if clientSecret != nil {
			*clientSecret = rs.Primary.Attributes["oauth.client_secret"]
		}
		if clientSecretHash != nil {
			*clientSecretHash = rs.Primary.Attributes["oauth.client_secret_hash"]
		}

		return nil
	}
}

func davinciApplicationSecret_CheckComputedValues(resourceName string) resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttrSet(fmt.Sprintf("pingone_davinci_application_secret.%s", resourceName), "id"),
	)
}

func davinciApplicationSecret_checkExpectedSecret(_ *testing.T, resourceName string, expectRotation bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[fmt.Sprintf("pingone_davinci_application_secret.%s", resourceName)]
		if !ok {
			return fmt.Errorf("resource not found: pingone_davinci_application_secret.%s", resourceName)
		}
		clientSecret, known := rs.Primary.Attributes["oauth.client_secret"]
		if known && strings.Trim(clientSecret, "*") != "" && strings.Trim(currentClientSecret, "*") != "" {
			if expectRotation && clientSecret == currentClientSecret {
				return fmt.Errorf("expected the current client secret to have rotated, but the secret has not changed")
			}
			if !expectRotation && clientSecret != currentClientSecret {
				return fmt.Errorf("expected the current client secret to remain unchanged")
			}
			return nil
		}

		// Compare credential fingerprints when cleartext is withheld or unavailable.
		clientSecretHash := rs.Primary.Attributes["oauth.client_secret_hash"]
		if clientSecretHash != "" && currentClientSecretHash != "" {
			if expectRotation && clientSecretHash == currentClientSecretHash {
				return fmt.Errorf("expected the current client secret to have rotated, but its hash has not changed")
			}
			if !expectRotation && clientSecretHash != currentClientSecretHash {
				return fmt.Errorf("expected the current client secret hash to remain unchanged")
			}
		}
		return nil
	}
}

func davinciApplicationSecret_ApplicationOnlyHCL(resourceName string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_davinci_application" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[2]s"
}
`, acctest.GenericSandboxEnvironment(), resourceName)
}

func davinciApplicationSecret_FirstRotateHCL(resourceName string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_davinci_application" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[2]s"
}

resource "pingone_davinci_application_secret" "%[2]s" {
  environment_id         = data.pingone_environment.general_test.id
  davinci_application_id = pingone_davinci_application.%[2]s.id
}
`, acctest.GenericSandboxEnvironment(), resourceName)
}

// Ensure that adding triggers doesn't cause a rotation
func davinciApplicationSecret_FirstNoRotateHCL(resourceName string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_davinci_application" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[2]s"
}

resource "pingone_davinci_application_secret" "%[2]s" {
  environment_id         = data.pingone_environment.general_test.id
  davinci_application_id = pingone_davinci_application.%[2]s.id
  rotation_trigger_values = {
    "trigger" = "initial"
  }
}
`, acctest.GenericSandboxEnvironment(), resourceName)
}

func davinciApplicationSecret_SecondRotateHCL(resourceName string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_davinci_application" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[2]s"
}

resource "pingone_davinci_application_secret" "%[2]s" {
  environment_id         = data.pingone_environment.general_test.id
  davinci_application_id = pingone_davinci_application.%[2]s.id
  rotation_trigger_values = {
    "trigger"    = "updated"
    "newtrigger" = "new"
  }
}
`, acctest.GenericSandboxEnvironment(), resourceName)
}

// Ensure that removing triggers doesn't cause a rotation
func davinciApplicationSecret_SecondNoRotateHCL(resourceName string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_davinci_application" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[2]s"
}

resource "pingone_davinci_application_secret" "%[2]s" {
  environment_id         = data.pingone_environment.general_test.id
  davinci_application_id = pingone_davinci_application.%[2]s.id
  rotation_trigger_values = {
    "trigger" = "updated"
  }
}
`, acctest.GenericSandboxEnvironment(), resourceName)
}

func davinciApplicationSecret_NewEnvHCL(environmentName, licenseID, resourceName string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_davinci_application" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id
  name           = "%[3]s"
}

resource "pingone_davinci_application_secret" "%[3]s" {
  environment_id         = pingone_environment.%[2]s.id
  davinci_application_id = pingone_davinci_application.%[3]s.id
  rotation_trigger_values = {
    "trigger" = "initial"
  }
}
`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, resourceName)
}
