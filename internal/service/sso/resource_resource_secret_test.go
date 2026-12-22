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

func TestAccResourceSecret_RemovalDrift(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_resource_secret.%s", resourceName)

	environmentName := acctest.ResourceNameGenEnvironment()

	name := resourceName

	licenseID := os.Getenv("PINGONE_LICENSE_ID")

	var resourceID, environmentID string

	var p1Client *client.Client
	var ctx = context.Background()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNewEnvironment(t)
			acctest.PreCheckNoBeta(t)
			p1Client = acctestlegacysdk.PreCheckTestClient(ctx, t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             sso.ResourceSecret_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// Test removal of the resource
			{
				Config: testAccResourceSecretConfig_Full(resourceName, name),
				Check:  sso.ResourceSecret_GetIDs(resourceFullName, &environmentID, &resourceID),
			},
			{
				PreConfig: func() {
					sso.Resource_RemovalDrift_PreConfig(ctx, p1Client.API.ManagementAPIClient, t, environmentID, resourceID)
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
			},
			// Test removal of the environment
			{
				Config: testAccResourceSecretConfig_NewEnv(environmentName, licenseID, resourceName, name),
				Check:  sso.ResourceSecret_GetIDs(resourceFullName, &environmentID, &resourceID),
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

func TestAccResourceSecret_HashDrift(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_resource_secret.%s", resourceName)
	parentFullName := fmt.Sprintf("pingone_resource.%s", resourceName)
	name := resourceName
	config := testAccResourceSecretConfig_Full(resourceName, name)

	var environmentID, resourceID, externalHash, parentID string

	var p1Client *client.Client
	ctx := context.Background()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			if !hashEnabledSecretTestResponse() {
				t.Skip("secret API hash behavior tests are disabled with PINGONE_DISABLE_SECRET_API_HASH_TESTS")
			}
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNoBeta(t)
			p1Client = acctestlegacysdk.PreCheckTestClient(ctx, t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             sso.ResourceSecret_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					sso.ResourceSecret_GetIDs(resourceFullName, &environmentID, &resourceID),
					resource.TestCheckResourceAttrWith(parentFullName, "id", func(value string) error {
						if value == "" {
							return fmt.Errorf("expected parent resource ID to be set")
						}
						parentID = value
						return nil
					}),
					resource.TestMatchResourceAttr(resourceFullName, "secret_hash", secretHashRegexp),
				),
			},
			{
				PreConfig: func() {
					response, _, err := p1Client.API.ManagementAPIClient.ResourceClientSecretApi.UpdateResourceSecret(ctx, environmentID, resourceID).ResourceSecret(*management.NewResourceSecret()).Execute()
					if err != nil {
						t.Fatalf("failed to rotate the resource secret externally: %v", err)
					}
					if response == nil {
						t.Fatal("external resource secret rotation returned no response")
					}
					hash, ok := response.GetSecretHashOk()
					if !ok || hash == nil || *hash == "" {
						t.Fatal("external resource secret rotation returned no secret hash")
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
							return fmt.Errorf("expected parent resource ID to be preserved")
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

func TestAccResourceSecret_Basic(t *testing.T) {
	t.Parallel()

	beforeImport := make(map[string]string)

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_resource_secret.%s", resourceName)

	name := resourceName

	fullStep := resource.TestStep{
		Config: testAccResourceSecretConfig_Full(resourceName, name),
		Check: resource.ComposeTestCheckFunc(
			resource.TestMatchResourceAttr(resourceFullName, "environment_id", verify.P1ResourceIDRegexpFullString),
			resource.TestMatchResourceAttr(resourceFullName, "resource_id", verify.P1ResourceIDRegexpFullString),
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
			acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             sso.ResourceSecret_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// Single from new
			fullStep,
			// Test importing the resource
			{
				ResourceName:      resourceFullName,
				ImportStateIdFunc: secretImportIDFunc(resourceFullName, "resource_id"),
				ImportState:       true,
				ImportStateCheck:  verifySecretImportState(resourceFullName, beforeImport),
			},
			{
				ResourceName:                         resourceFullName,
				ImportStateIdFunc:                    secretImportIDFunc(resourceFullName, "resource_id"),
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "resource_id",
				ImportStateVerifyIgnore:              secretImportStateVerifyIgnore,
			},
		},
	})
}

func TestAccResourceSecret_Rotation(t *testing.T) {
	t.Parallel()

	beforeImport := make(map[string]string)

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_resource_secret.%s", resourceName)

	name := resourceName

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		ExternalProviders: map[string]resource.ExternalProvider{
			"time": {
				VersionConstraint: "0.11.1",
				Source:            "hashicorp/time",
			},
		},
		CheckDestroy: sso.ResourceSecret_CheckDestroy,
		ErrorCheck:   acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// Single from new
			{
				Config: testAccResourceSecretConfig_Rotation1(resourceName, name),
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
				Config: testAccResourceSecretConfig_Rotation2(resourceName, name),
				Check: resource.ComposeTestCheckFunc(
					previousSecretAcceptanceCheck(resourceFullName),
					resource.TestMatchResourceAttr(resourceFullName, "previous.expires_at", verify.RFC3339Regexp),
					resource.TestCheckNoResourceAttr(resourceFullName, "previous.last_used"),
					secretOrHashAcceptanceCheck(resourceFullName, "secret", "secret_hash"),
					captureSecretImportState(resourceFullName, &beforeImport),
				),
			},
			{
				Config:  testAccResourceSecretConfig_Rotation2(resourceName, name),
				Destroy: true,
			},
			{
				Config: testAccResourceSecretConfig_Rotation2(resourceName, name),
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
				ImportStateIdFunc: secretImportIDFunc(resourceFullName, "resource_id"),
				ImportState:       true,
				ImportStateCheck:  verifySecretImportState(resourceFullName, beforeImport),
			},
			{
				ResourceName:                         resourceFullName,
				ImportStateIdFunc:                    secretImportIDFunc(resourceFullName, "resource_id"),
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "resource_id",
				ImportStateVerifyIgnore:              secretImportStateVerifyIgnore,
			},
		},
	})
}

func TestAccResourceSecret_PreviousExpiryUpdate(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_resource_secret.%s", resourceName)
	timeOffsetFullName := fmt.Sprintf("time_offset.%s", resourceName)

	name := resourceName

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		ExternalProviders: map[string]resource.ExternalProvider{
			"time": {
				VersionConstraint: "0.11.1",
				Source:            "hashicorp/time",
			},
		},
		CheckDestroy: sso.ResourceSecret_CheckDestroy,
		ErrorCheck:   acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			{
				Config: testAccResourceSecretConfig_Full(resourceName, name),
				Check:  secretOrHashAcceptanceCheck(resourceFullName, "secret", "secret_hash"),
			},
			{
				Config: testAccResourceSecretConfig_PreviousExpiry(resourceName, name, 10),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceFullName, "previous.expires_at", timeOffsetFullName, "rfc3339"),
					secretOrHashAcceptanceCheck(resourceFullName, "secret", "secret_hash"),
					previousSecretAcceptanceCheck(resourceFullName),
				),
			},
			{
				Config: testAccResourceSecretConfig_PreviousExpiry(resourceName, name, 20),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceFullName, "previous.expires_at", timeOffsetFullName, "rfc3339"),
					secretOrHashAcceptanceCheck(resourceFullName, "secret", "secret_hash"),
					previousSecretAcceptanceCheck(resourceFullName),
				),
			},
			{
				Config:   testAccResourceSecretConfig_PreviousExpiry(resourceName, name, 20),
				PlanOnly: true,
			},
		},
	})
}

func TestAccResourceSecret_ReplaceTriggers(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_resource_secret.%s", resourceName)

	name := resourceName

	triggerAStep1 := resource.TestStep{
		Config: testAccResourceSecretConfig_ReplaceTriggerA1(resourceName, name),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceFullName, "regenerate_trigger_values.triggerA", "triggerAValue1"),
			resource.TestCheckNoResourceAttr(resourceFullName, "regenerate_trigger_values.triggerB"),
		),
	}

	triggerAStep2 := resource.TestStep{
		Config: testAccResourceSecretConfig_ReplaceTriggerA2(resourceName, name),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceFullName, "regenerate_trigger_values.triggerA", "triggerAValue2"),
			resource.TestCheckNoResourceAttr(resourceFullName, "regenerate_trigger_values.triggerB"),
		),
	}

	addTriggerBStep := resource.TestStep{
		Config: testAccResourceSecretConfig_ReplaceTriggerB1(resourceName, name),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceFullName, "regenerate_trigger_values.triggerA", "triggerAValue2"),
			resource.TestCheckResourceAttr(resourceFullName, "regenerate_trigger_values.triggerB", "triggerBValue1"),
		),
	}

	removeTriggerBStep := resource.TestStep{
		Config: testAccResourceSecretConfig_ReplaceTriggerB2(resourceName, name),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceFullName, "regenerate_trigger_values.triggerA", "triggerAValue2"),
			resource.TestCheckNoResourceAttr(resourceFullName, "regenerate_trigger_values.triggerB"),
		),
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             sso.ResourceSecret_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			triggerAStep1,
			triggerAStep2,
			addTriggerBStep,
			removeTriggerBStep,
		},
	})
}

func TestAccResourceSecret_BadParameters(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_resource_secret.%s", resourceName)

	name := resourceName

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             sso.ResourceSecret_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// Configure
			{
				Config: testAccResourceSecretConfig_Full(resourceName, name),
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

func testAccResourceSecretConfig_NewEnv(environmentName, licenseID, resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_resource" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id

  name = "%[4]s"
}

resource "pingone_resource_secret" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id
  resource_id    = pingone_resource.%[3]s.id
}
`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, resourceName, name)
}

func testAccResourceSecretConfig_Full(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_resource" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id

  name = "%[3]s"
}

resource "pingone_resource_secret" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  resource_id    = pingone_resource.%[2]s.id
}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}

func testAccResourceSecretConfig_Rotation1(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_resource" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id

  name = "%[3]s"
}

resource "pingone_resource_secret" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  resource_id    = pingone_resource.%[2]s.id
}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}

func testAccResourceSecretConfig_Rotation2(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_resource" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id

  name = "%[3]s"
}

resource "time_offset" "%[2]s" {
  offset_minutes = 10
}

resource "pingone_resource_secret" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  resource_id    = pingone_resource.%[2]s.id

  previous = {
    expires_at = time_offset.%[2]s.rfc3339
  }
}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}

func testAccResourceSecretConfig_PreviousExpiry(resourceName, name string, offsetMinutes int) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_resource" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id

  name = "%[3]s"
}

resource "time_offset" "%[2]s" {
  offset_minutes = %[4]d
}

resource "pingone_resource_secret" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  resource_id    = pingone_resource.%[2]s.id

  previous = {
    expires_at = time_offset.%[2]s.rfc3339
  }
}`, acctest.GenericSandboxEnvironment(), resourceName, name, offsetMinutes)
}

func testAccResourceSecretConfig_ReplaceTriggerA1(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_resource" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id

  name = "%[3]s"
}

resource "pingone_resource_secret" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  resource_id    = pingone_resource.%[2]s.id

  regenerate_trigger_values = {
    "triggerA" : "triggerAValue1",
  }
}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}

func testAccResourceSecretConfig_ReplaceTriggerA2(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_resource" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id

  name = "%[3]s"
}

resource "pingone_resource_secret" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  resource_id    = pingone_resource.%[2]s.id

  regenerate_trigger_values = {
    "triggerA" : "triggerAValue2",
  }
}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}

func testAccResourceSecretConfig_ReplaceTriggerB1(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_resource" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id

  name = "%[3]s"
}

resource "pingone_resource_secret" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  resource_id    = pingone_resource.%[2]s.id

  regenerate_trigger_values = {
    "triggerA" : "triggerAValue2",
    "triggerB" : "triggerBValue1",
  }
}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}

func testAccResourceSecretConfig_ReplaceTriggerB2(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_resource" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[3]s"
}

resource "pingone_resource_secret" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id

  resource_id = pingone_resource.%[2]s.id

  regenerate_trigger_values = {
    "triggerA" : "triggerAValue2",
  }
}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}
