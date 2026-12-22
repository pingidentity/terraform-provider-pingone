// Copyright © 2026 Ping Identity Corporation

package sso_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/pingidentity/pingone-go-sdk-legacy/management"
	"github.com/pingidentity/terraform-provider-pingone/internal/acctest"
	acctestlegacysdk "github.com/pingidentity/terraform-provider-pingone/internal/acctest/legacysdk"
	baselegacysdk "github.com/pingidentity/terraform-provider-pingone/internal/acctest/service/base/legacysdk"
	"github.com/pingidentity/terraform-provider-pingone/internal/acctest/service/sso"
	client "github.com/pingidentity/terraform-provider-pingone/internal/client"
	"github.com/pingidentity/terraform-provider-pingone/internal/verify"
)

var secretHashRegexp = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)

func TestAccApplicationSecret_RemovalDrift(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_application_secret.%s", resourceName)

	environmentName := acctest.ResourceNameGenEnvironment()

	name := resourceName

	licenseID := os.Getenv("PINGONE_LICENSE_ID")

	var applicationID, environmentID string

	var p1Client *client.Client
	var ctx = context.Background()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNewEnvironment(t)
			// acctest.PreCheckNoBeta(t)
			p1Client = acctestlegacysdk.PreCheckTestClient(ctx, t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             sso.ApplicationSecret_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// Test removal of the application
			{
				Config: testAccApplicationSecretConfig_Full(resourceName, name),
				Check:  sso.ApplicationSecret_GetIDs(resourceFullName, &environmentID, &applicationID),
			},
			{
				PreConfig: func() {
					sso.Application_RemovalDrift_PreConfig(ctx, p1Client.API.ManagementAPIClient, t, environmentID, applicationID)
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
			},
			// Test removal of the environment
			{
				Config: testAccApplicationSecretConfig_NewEnv(environmentName, licenseID, resourceName, name),
				Check:  sso.ApplicationSecret_GetIDs(resourceFullName, &environmentID, &applicationID),
			},
			{
				PreConfig: func() {
					baselegacysdk.Environment_RemovalDrift_PreConfig(ctx, p1Client.API.ManagementAPIClient, t, environmentID)
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccApplicationSecret_HashDrift(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_application_secret.%s", resourceName)
	parentFullName := fmt.Sprintf("pingone_application.%s", resourceName)
	name := resourceName
	config := testAccApplicationSecretConfig_Full(resourceName, name)

	var environmentID, applicationID, externalHash, parentID string

	var p1Client *client.Client
	ctx := context.Background()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			if !hashEnabledSecretTestResponse() {
				t.Skip("secret API hash behavior tests are disabled with PINGONE_DISABLE_SECRET_API_HASH_TESTS")
			}
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			// acctest.PreCheckNoBeta(t)
			p1Client = acctestlegacysdk.PreCheckTestClient(ctx, t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             sso.ApplicationSecret_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					sso.ApplicationSecret_GetIDs(resourceFullName, &environmentID, &applicationID),
					resource.TestCheckResourceAttrWith(parentFullName, "id", func(value string) error {
						if value == "" {
							return fmt.Errorf("expected parent application ID to be set")
						}
						parentID = value
						return nil
					}),
					resource.TestMatchResourceAttr(resourceFullName, "secret_hash", secretHashRegexp),
				),
			},
			{
				PreConfig: func() {
					response, _, err := p1Client.API.ManagementAPIClient.ApplicationSecretApi.UpdateApplicationSecret(ctx, environmentID, applicationID).ApplicationSecret(*management.NewApplicationSecret()).Execute()
					if err != nil {
						t.Fatalf("failed to rotate the application secret externally: %v", err)
					}
					if response == nil {
						t.Fatal("external application secret rotation returned no response")
					}
					hash, ok := response.GetSecretHashOk()
					if !ok || hash == nil || *hash == "" {
						t.Fatal("external application secret rotation returned no secret hash")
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
					resource.TestCheckResourceAttrWith(resourceFullName, "secret_hash", func(value string) error {
						if value == externalHash {
							return fmt.Errorf("expected a new secret hash different from the external rotation")
						}
						return nil
					}),
					resource.TestMatchResourceAttr(resourceFullName, "secret_hash", secretHashRegexp),
					resource.TestCheckResourceAttrSet(resourceFullName, "secret"),
					resource.TestCheckResourceAttrWith(parentFullName, "id", func(value string) error {
						if value != parentID {
							return fmt.Errorf("expected parent application ID to be preserved")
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

func TestAccApplicationSecret_Basic(t *testing.T) {
	t.Parallel()

	beforeImport := make(map[string]string)

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_application_secret.%s", resourceName)

	name := resourceName

	fullStep := resource.TestStep{
		Config: testAccApplicationSecretConfig_Full(resourceName, name),
		Check: resource.ComposeTestCheckFunc(
			resource.TestMatchResourceAttr(resourceFullName, "environment_id", verify.P1ResourceIDRegexpFullString),
			resource.TestMatchResourceAttr(resourceFullName, "application_id", verify.P1ResourceIDRegexpFullString),
			resource.TestCheckNoResourceAttr(resourceFullName, "previous.secret"),
			resource.TestCheckNoResourceAttr(resourceFullName, "previous.secret_hash"),
			resource.TestCheckNoResourceAttr(resourceFullName, "previous.expires_at"),
			resource.TestCheckNoResourceAttr(resourceFullName, "previous.last_used"),
			secretOrHashAcceptanceCheck(resourceFullName, "secret", "secret_hash"),
			captureSecretImportState(resourceFullName, &beforeImport),
		),
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			// acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             sso.ApplicationSecret_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// Single from new
			fullStep,
			// Test importing the resource
			{
				ResourceName:      resourceFullName,
				ImportStateIdFunc: secretImportIDFunc(resourceFullName, "application_id"),
				ImportState:       true,
				ImportStateCheck:  verifySecretImportState(resourceFullName, beforeImport),
			},
			{
				ResourceName:                         resourceFullName,
				ImportStateIdFunc:                    secretImportIDFunc(resourceFullName, "application_id"),
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "application_id",
				ImportStateVerifyIgnore:              secretImportStateVerifyIgnore,
			},
		},
	})
}

func TestAccApplicationSecret_Rotation(t *testing.T) {
	t.Parallel()

	beforeImport := make(map[string]string)

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_application_secret.%s", resourceName)

	name := resourceName

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			// acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		ExternalProviders: map[string]resource.ExternalProvider{
			"time": {
				VersionConstraint: "0.11.1",
				Source:            "hashicorp/time",
			},
		},
		CheckDestroy: sso.ApplicationSecret_CheckDestroy,
		ErrorCheck:   acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// Single from new
			{
				Config: testAccApplicationSecretConfig_Rotation1(resourceName, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(resourceFullName, "previous.secret"),
					resource.TestCheckNoResourceAttr(resourceFullName, "previous.secret_hash"),
					resource.TestCheckNoResourceAttr(resourceFullName, "previous.expires_at"),
					resource.TestCheckNoResourceAttr(resourceFullName, "previous.last_used"),
					secretOrHashAcceptanceCheck(resourceFullName, "secret", "secret_hash"),
					captureSecretImportState(resourceFullName, &beforeImport),
				),
			},
			{
				Config: testAccApplicationSecretConfig_Rotation2(resourceName, name),
				Check: resource.ComposeTestCheckFunc(
					previousSecretAcceptanceCheck(resourceFullName),
					resource.TestMatchResourceAttr(resourceFullName, "previous.expires_at", verify.RFC3339Regexp),
					resource.TestCheckNoResourceAttr(resourceFullName, "previous.last_used"),
					secretOrHashAcceptanceCheck(resourceFullName, "secret", "secret_hash"),
					captureSecretImportState(resourceFullName, &beforeImport),
				),
			},
			{
				Config:  testAccApplicationSecretConfig_Rotation2(resourceName, name),
				Destroy: true,
			},
			{
				Config: testAccApplicationSecretConfig_Rotation2(resourceName, name),
				Check: resource.ComposeTestCheckFunc(
					previousSecretAcceptanceCheck(resourceFullName),
					resource.TestMatchResourceAttr(resourceFullName, "previous.expires_at", verify.RFC3339Regexp),
					resource.TestCheckNoResourceAttr(resourceFullName, "previous.last_used"),
					secretOrHashAcceptanceCheck(resourceFullName, "secret", "secret_hash"),
					captureSecretImportState(resourceFullName, &beforeImport),
				),
			},
			// Test importing the resource
			{
				ResourceName:      resourceFullName,
				ImportStateIdFunc: secretImportIDFunc(resourceFullName, "application_id"),
				ImportState:       true,
				ImportStateCheck:  verifySecretImportState(resourceFullName, beforeImport),
			},
			{
				ResourceName:                         resourceFullName,
				ImportStateIdFunc:                    secretImportIDFunc(resourceFullName, "application_id"),
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "application_id",
				ImportStateVerifyIgnore:              secretImportStateVerifyIgnore,
			},
		},
	})
}

func TestAccApplicationSecret_PreviousExpiryUpdate(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_application_secret.%s", resourceName)
	timeOffsetFullName := fmt.Sprintf("time_offset.%s", resourceName)
	applicationFullName := fmt.Sprintf("pingone_application.%s", resourceName)

	var applicationID string

	name := resourceName

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			// acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		ExternalProviders: map[string]resource.ExternalProvider{
			"time": {
				VersionConstraint: "0.11.1",
				Source:            "hashicorp/time",
			},
		},
		CheckDestroy: sso.ApplicationSecret_CheckDestroy,
		ErrorCheck:   acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// First generation has no earlier credential to retain, even with configured expiry.
			{
				Config: testAccApplicationSecretConfig_PreviousExpiry(resourceName, name, 10),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceFullName, "previous.expires_at", timeOffsetFullName, "rfc3339"),
					resource.TestCheckResourceAttrWith(applicationFullName, "id", func(value string) error {
						applicationID = value
						return nil
					}),
					secretOrHashAcceptanceCheck(resourceFullName, "secret", "secret_hash"),
					previousInitialRetentionAcceptanceCheck(resourceFullName),
				),
			},
			// A subsequent rotation retains the current secret and supplies its fingerprint, without cleartext.
			{
				Config: testAccApplicationSecretConfig_PreviousExpiry(resourceName, name, 20),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceFullName, "previous.expires_at", timeOffsetFullName, "rfc3339"),
					resource.TestCheckResourceAttrWith(applicationFullName, "id", func(value string) error {
						if value != applicationID {
							return fmt.Errorf("application was replaced during an expiry update")
						}
						return nil
					}),
					secretOrHashAcceptanceCheck(resourceFullName, "secret", "secret_hash"),
					previousRetainedCredentialAcceptanceCheck(resourceFullName),
				),
			},
			{
				Config:   testAccApplicationSecretConfig_PreviousExpiry(resourceName, name, 20),
				PlanOnly: true,
			},
			// Removing configured retention lets the API omit previous entirely.
			{
				Config: testAccApplicationSecretConfig_PreviousExpiryWithoutRetention(resourceName, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(resourceFullName, "previous.secret"),
					resource.TestCheckNoResourceAttr(resourceFullName, "previous.secret_hash"),
					resource.TestCheckNoResourceAttr(resourceFullName, "previous.expires_at"),
					resource.TestCheckNoResourceAttr(resourceFullName, "previous.last_used"),
					secretOrHashAcceptanceCheck(resourceFullName, "secret", "secret_hash"),
					resource.TestCheckResourceAttrWith(applicationFullName, "id", func(value string) error {
						if value != applicationID {
							return fmt.Errorf("application was replaced while removing retention")
						}
						return nil
					}),
				),
			},
			{
				Config:   testAccApplicationSecretConfig_PreviousExpiryWithoutRetention(resourceName, name),
				PlanOnly: true,
			},
		},
	})
}

func TestAccApplicationSecret_ReplaceTriggers(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_application_secret.%s", resourceName)

	name := resourceName

	triggerAStep1 := resource.TestStep{
		Config: testAccApplicationSecretConfig_ReplaceTriggerA1(resourceName, name),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceFullName, "regenerate_trigger_values.triggerA", "triggerAValue1"),
			resource.TestCheckNoResourceAttr(resourceFullName, "regenerate_trigger_values.triggerB"),
		),
	}

	triggerAStep2 := resource.TestStep{
		Config: testAccApplicationSecretConfig_ReplaceTriggerA2(resourceName, name),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceFullName, "regenerate_trigger_values.triggerA", "triggerAValue2"),
			resource.TestCheckNoResourceAttr(resourceFullName, "regenerate_trigger_values.triggerB"),
		),
	}

	addTriggerBStep := resource.TestStep{
		Config: testAccApplicationSecretConfig_ReplaceTriggerB1(resourceName, name),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceFullName, "regenerate_trigger_values.triggerA", "triggerAValue2"),
			resource.TestCheckResourceAttr(resourceFullName, "regenerate_trigger_values.triggerB", "triggerBValue1"),
		),
	}

	removeTriggerBStep := resource.TestStep{
		Config: testAccApplicationSecretConfig_ReplaceTriggerB2(resourceName, name),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceFullName, "regenerate_trigger_values.triggerA", "triggerAValue2"),
			resource.TestCheckNoResourceAttr(resourceFullName, "regenerate_trigger_values.triggerB"),
		),
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			// acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             sso.ApplicationSecret_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			triggerAStep1,
			triggerAStep2,
			addTriggerBStep,
			removeTriggerBStep,
		},
	})
}

func TestAccApplicationSecret_BadParameters(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_application_secret.%s", resourceName)

	name := resourceName

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			// acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             sso.ApplicationSecret_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// Configure
			{
				Config: testAccApplicationSecretConfig_Full(resourceName, name),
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
				ImportStateId: "badformat/badformat/badformat",
				ImportState:   true,
				ExpectError:   regexp.MustCompile(`Unexpected Import Identifier`),
			},
		},
	})
}

func testAccApplicationSecretConfig_NewEnv(environmentName, licenseID, resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_application" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id
  name           = "%[4]s"
  enabled        = true

  oidc_options = {
    type                       = "WEB_APP"
    grant_types                = ["AUTHORIZATION_CODE", "REFRESH_TOKEN"]
    response_types             = ["CODE"]
    token_endpoint_auth_method = "CLIENT_SECRET_BASIC"
    redirect_uris              = ["https://www.pingidentity.com"]
  }
}

resource "pingone_application_secret" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id
  application_id = pingone_application.%[3]s.id
}
`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, resourceName, name)
}

func testAccApplicationSecretConfig_Full(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_application" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[3]s"
  enabled        = true

  oidc_options = {
    type                       = "SINGLE_PAGE_APP"
    grant_types                = ["AUTHORIZATION_CODE"]
    response_types             = ["CODE"]
    token_endpoint_auth_method = "CLIENT_SECRET_BASIC"
    redirect_uris              = ["https://www.pingidentity.com"]
  }
}

resource "pingone_application_secret" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  application_id = pingone_application.%[2]s.id
}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}

func testAccApplicationSecretConfig_Rotation1(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_application" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[3]s"
  enabled        = true

  oidc_options = {
    type                       = "SINGLE_PAGE_APP"
    grant_types                = ["AUTHORIZATION_CODE"]
    response_types             = ["CODE"]
    token_endpoint_auth_method = "CLIENT_SECRET_BASIC"
    redirect_uris              = ["https://www.pingidentity.com"]
  }
}

resource "pingone_application_secret" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  application_id = pingone_application.%[2]s.id
}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}

func testAccApplicationSecretConfig_Rotation2(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_application" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[3]s"
  enabled        = true

  oidc_options = {
    type                       = "SINGLE_PAGE_APP"
    grant_types                = ["AUTHORIZATION_CODE"]
    response_types             = ["CODE"]
    token_endpoint_auth_method = "CLIENT_SECRET_BASIC"
    redirect_uris              = ["https://www.pingidentity.com"]
  }
}

resource "time_offset" "%[2]s" {
  offset_minutes = 10
}

resource "pingone_application_secret" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  application_id = pingone_application.%[2]s.id

  previous = {
    expires_at = time_offset.%[2]s.rfc3339
  }
}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}

func testAccApplicationSecretConfig_PreviousExpiry(resourceName, name string, offsetMinutes int) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_application" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[3]s"
  enabled        = true

  oidc_options = {
    type                       = "WEB_APP"
    grant_types                = ["AUTHORIZATION_CODE"]
    response_types             = ["CODE"]
    token_endpoint_auth_method = "CLIENT_SECRET_BASIC"
    redirect_uris              = ["https://www.pingidentity.com"]
  }
}

resource "time_offset" "%[2]s" {
  offset_minutes = %[4]d
}

resource "pingone_application_secret" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  application_id = pingone_application.%[2]s.id

  previous = {
    expires_at = time_offset.%[2]s.rfc3339
  }
}`, acctest.GenericSandboxEnvironment(), resourceName, name, offsetMinutes)
}

func testAccApplicationSecretConfig_PreviousExpiryWithoutRetention(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_application" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[3]s"
  enabled        = true

  oidc_options = {
    type                       = "WEB_APP"
    grant_types                = ["AUTHORIZATION_CODE"]
    response_types             = ["CODE"]
    token_endpoint_auth_method = "CLIENT_SECRET_BASIC"
    redirect_uris              = ["https://www.pingidentity.com"]
  }
}

resource "pingone_application_secret" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  application_id = pingone_application.%[2]s.id
}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}

func testAccApplicationSecretConfig_ReplaceTriggerA1(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_application" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[3]s"
  enabled        = true

  oidc_options = {
    type                       = "SINGLE_PAGE_APP"
    grant_types                = ["AUTHORIZATION_CODE"]
    response_types             = ["CODE"]
    token_endpoint_auth_method = "CLIENT_SECRET_BASIC"
    redirect_uris              = ["https://www.pingidentity.com"]
  }
}

resource "pingone_application_secret" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  application_id = pingone_application.%[2]s.id

  regenerate_trigger_values = {
    "triggerA" : "triggerAValue1",
  }
}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}

func testAccApplicationSecretConfig_ReplaceTriggerA2(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_application" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[3]s"
  enabled        = true

  oidc_options = {
    type                       = "SINGLE_PAGE_APP"
    grant_types                = ["AUTHORIZATION_CODE"]
    response_types             = ["CODE"]
    token_endpoint_auth_method = "CLIENT_SECRET_BASIC"
    redirect_uris              = ["https://www.pingidentity.com"]
  }
}

resource "pingone_application_secret" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  application_id = pingone_application.%[2]s.id

  regenerate_trigger_values = {
    "triggerA" : "triggerAValue2",
  }
}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}

func testAccApplicationSecretConfig_ReplaceTriggerB1(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_application" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[3]s"
  enabled        = true

  oidc_options = {
    type                       = "SINGLE_PAGE_APP"
    grant_types                = ["AUTHORIZATION_CODE"]
    response_types             = ["CODE"]
    token_endpoint_auth_method = "CLIENT_SECRET_BASIC"
    redirect_uris              = ["https://www.pingidentity.com"]
  }
}

resource "pingone_application_secret" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  application_id = pingone_application.%[2]s.id

  regenerate_trigger_values = {
    "triggerA" : "triggerAValue2",
    "triggerB" : "triggerBValue1",
  }
}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}

func testAccApplicationSecretConfig_ReplaceTriggerB2(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_application" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[3]s"
  enabled        = true

  oidc_options = {
    type                       = "SINGLE_PAGE_APP"
    grant_types                = ["AUTHORIZATION_CODE"]
    response_types             = ["CODE"]
    token_endpoint_auth_method = "CLIENT_SECRET_BASIC"
    redirect_uris              = ["https://www.pingidentity.com"]
  }
}

resource "pingone_application_secret" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  application_id = pingone_application.%[2]s.id

  regenerate_trigger_values = {
    "triggerA" : "triggerAValue2",
  }
}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}
