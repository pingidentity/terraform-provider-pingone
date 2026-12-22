// Copyright © 2026 Ping Identity Corporation

// This file relates to a beta feature described in CDI-492 and should be modified or removed on completion of CDI-631

//go:build beta

package beta_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/pingidentity/terraform-provider-pingone/internal/acctest"
	"github.com/pingidentity/terraform-provider-pingone/internal/acctest/service/sso"
	"github.com/pingidentity/terraform-provider-pingone/internal/service/sso/helpers/beta"
)

var secretHashRegexp = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)

func TestAccApplicationSecret_ImportedApp_Rotation(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_application_secret.%s", resourceName)
	dataSourceFullName := fmt.Sprintf("data.pingone_application_secret.%s", resourceName)

	name := resourceName

	clientIDValue := fmt.Sprintf("imported-client-id-%s", resourceName)
	clientSecretValue := "imported-client-secret"
	var (
		previousClearSecret string
		previousSecretHash  string
	)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckBeta(t)
			acctest.PreCheckSupportsRegion(t, []string{"NA"})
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
				Config: testAccApplicationSecretConfig_ImportedApp_Rotation1(resourceName, name, clientIDValue, clientSecretValue),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(dataSourceFullName, "previous.secret"),
					resource.TestCheckNoResourceAttr(dataSourceFullName, "previous.secret_hash"),
					resource.TestCheckNoResourceAttr(dataSourceFullName, "previous.expires_at"),
					resource.TestCheckNoResourceAttr(dataSourceFullName, "previous.last_used"),
					applicationBetaInitialSecretCheck(dataSourceFullName, clientSecretValue, &previousClearSecret, &previousSecretHash),
				),
			},
			{
				Config: testAccApplicationSecretConfig_ImportedApp_Rotation2(resourceName, name, clientIDValue, clientSecretValue),
				Check: resource.ComposeTestCheckFunc(
					applicationBetaSecretChangedCheck(resourceFullName, "rotation", &previousClearSecret, &previousSecretHash),
				),
			},
			{
				Config:  testAccApplicationSecretConfig_ImportedApp_Rotation2(resourceName, name, clientIDValue, clientSecretValue),
				Destroy: true,
			},
			{
				Config: testAccApplicationSecretConfig_ImportedApp_Rotation2(resourceName, name, clientIDValue, clientSecretValue),
				Check: resource.ComposeTestCheckFunc(
					applicationBetaSecretChangedCheck(resourceFullName, "recreation", &previousClearSecret, &previousSecretHash),
				),
			},
		},
	})
}

func applicationBetaInitialSecretCheck(resourceFullName, expectedClearSecret string, previousClearSecret, previousSecretHash *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceFullName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceFullName)
		}

		secret := rs.Primary.Attributes["secret"]
		hash := rs.Primary.Attributes["secret_hash"]
		*previousClearSecret = secret
		*previousSecretHash = hash

		if strings.Trim(secret, "*") == "" && hash == "" {
			return fmt.Errorf("expected a clear secret or hash, but neither was returned")
		}
		if secret != "" && secret != expectedClearSecret {
			return fmt.Errorf("expected the imported client secret to be preserved")
		}
		if hash != "" && !secretHashRegexp.MatchString(hash) {
			return fmt.Errorf("unexpected secret hash format: %s", hash)
		}
		return nil
	}
}

func applicationBetaSecretChangedCheck(resourceFullName, operation string, previousClearSecret, previousSecretHash *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceFullName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceFullName)
		}

		secret := rs.Primary.Attributes["secret"]
		hash := rs.Primary.Attributes["secret_hash"]
		if hash != "" && !secretHashRegexp.MatchString(hash) {
			return fmt.Errorf("unexpected secret hash format: %s", hash)
		}

		if secret != "" && strings.Trim(secret, "*") != "" {
			if secret == *previousClearSecret {
				return fmt.Errorf("secret did not change during %s", operation)
			}
		} else if hash != "" && *previousSecretHash != "" {
			if hash == *previousSecretHash {
				return fmt.Errorf("secret hash did not change during %s", operation)
			}
		} else {
			return fmt.Errorf("cannot prove %s without a clear secret or prior and current hashes", operation)
		}

		if secret != "" {
			*previousClearSecret = secret
		}
		if hash != "" {
			*previousSecretHash = hash
		}
		return nil
	}
}

func testAccApplicationSecretConfig_ImportedApp_Rotation1(resourceName, name, clientID, clientSecret string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_application" "%[2]s" {
  environment_id = data.pingone_environment.app_import_ff_test.id
  name           = "%[3]s"
  enabled        = true

  oidc_options = {
    type                       = "WEB_APP"
    grant_types                = ["AUTHORIZATION_CODE"]
    response_types             = ["CODE"]
    token_endpoint_auth_method = "CLIENT_SECRET_BASIC"
    redirect_uris              = ["https://www.pingidentity.com"]

    client_id             = "%[4]s"
    initial_client_secret = "%[5]s"
  }
}

data "pingone_application_secret" "%[2]s" {
  environment_id = data.pingone_environment.app_import_ff_test.id
  application_id = pingone_application.%[2]s.id
}`, beta.AppImportFFSandboxEnvironment(), resourceName, name, clientID, clientSecret)
}

func testAccApplicationSecretConfig_ImportedApp_Rotation2(resourceName, name, clientID, clientSecret string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_application" "%[2]s" {
  environment_id = data.pingone_environment.app_import_ff_test.id
  name           = "%[3]s"
  enabled        = true

  oidc_options = {
    type                       = "WEB_APP"
    grant_types                = ["AUTHORIZATION_CODE"]
    response_types             = ["CODE"]
    token_endpoint_auth_method = "CLIENT_SECRET_BASIC"
    redirect_uris              = ["https://www.pingidentity.com"]

    client_id             = "%[4]s"
    initial_client_secret = "%[5]s"
  }
}

resource "time_offset" "%[2]s" {
  offset_minutes = 10
}

resource "pingone_application_secret" "%[2]s" {
  environment_id = data.pingone_environment.app_import_ff_test.id
  application_id = pingone_application.%[2]s.id
}`, beta.AppImportFFSandboxEnvironment(), resourceName, name, clientID, clientSecret)
}
