// Copyright © 2026 Ping Identity Corporation

// This file relates to a beta feature described in CDI-1533 (external IdP account linking attribute)

//go:build beta

package beta_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/pingidentity/terraform-provider-pingone/internal/acctest"
	"github.com/pingidentity/terraform-provider-pingone/internal/acctest/service/sso"
)

func TestAccIdentityProvider_OIDC_ExternalIdpAccountLinkingAttribute(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_identity_provider.%s", resourceName)

	name := resourceName

	fullStep := resource.TestStep{
		Config: testAccIdentityProviderConfig_OIDC_ExternalIdpAccountLinkingAttribute(resourceName, name, "providerAttributes.email"),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceFullName, "openid_connect.external_idp_account_linking_attribute", "providerAttributes.email"),
		),
	}

	defaultStep := resource.TestStep{
		Config: testAccIdentityProviderConfig_OIDC_ExternalIdpAccountLinkingAttribute(resourceName, name, "providerAttributes.sub"),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceFullName, "openid_connect.external_idp_account_linking_attribute", "providerAttributes.sub"),
		),
	}

	// A config without the attribute, used to verify that removing it from the
	// configuration restores the protocol default (the API rejects PUT requests
	// that omit the attribute once it has been set, so restoring the default is
	// implemented by explicitly sending the default value).
	noAttributeStep := resource.TestStep{
		Config: testAccIdentityProviderConfig_OIDC_Minimal(resourceName, name),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceFullName, "openid_connect.external_idp_account_linking_attribute", "providerAttributes.sub"),
		),
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckBeta(t)
			acctest.PreCheckExternalIdpAccountLinking(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             sso.IdentityProvider_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// Full: set an override
			fullStep,
			{
				Config:  testAccIdentityProviderConfig_OIDC_ExternalIdpAccountLinkingAttribute(resourceName, name, "providerAttributes.email"),
				Destroy: true,
			},
			// Restore the protocol default explicitly
			defaultStep,
			{
				Config:  testAccIdentityProviderConfig_OIDC_ExternalIdpAccountLinkingAttribute(resourceName, name, "providerAttributes.sub"),
				Destroy: true,
			},
			// Change
			fullStep,
			// Remove the attribute from the configuration: the protocol default
			// must be restored
			noAttributeStep,
			// Re-set an override afterwards to confirm the toggle works both ways
			fullStep,
			defaultStep,
			// Test importing the resource
			{
				ResourceName: resourceFullName,
				ImportStateIdFunc: func() resource.ImportStateIdFunc {
					return func(s *terraform.State) (string, error) {
						rs, ok := s.RootModule().Resources[resourceFullName]
						if !ok {
							return "", fmt.Errorf("resource not found: %s", resourceFullName)
						}

						return fmt.Sprintf("%s/%s", rs.Primary.Attributes["environment_id"], rs.Primary.ID), nil
					}
				}(),
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Bad parameters: value must be prefixed with `providerAttributes.`
			{
				Config:      testAccIdentityProviderConfig_OIDC_ExternalIdpAccountLinkingAttribute(resourceName, name, "email"),
				ExpectError: regexp.MustCompile("must be prefixed with"),
			},
			// Revert to a clean config so the post-test destroy succeeds
			{
				Config: testAccIdentityProviderConfig_OIDC_ExternalIdpAccountLinkingAttribute(resourceName, name, "providerAttributes.sub"),
			},
		},
	})
}

func TestAccIdentityProvider_SAML_ExternalIdpAccountLinkingAttribute(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_identity_provider.%s", resourceName)

	name := resourceName

	pem_cert := os.Getenv("PINGONE_KEY_PEM_CERT")

	fullStep := resource.TestStep{
		Config: testAccIdentityProviderConfig_SAML_ExternalIdpAccountLinkingAttribute(resourceName, name, pem_cert, "providerAttributes.email"),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceFullName, "saml.external_idp_account_linking_attribute", "providerAttributes.email"),
		),
	}

	defaultStep := resource.TestStep{
		Config: testAccIdentityProviderConfig_SAML_ExternalIdpAccountLinkingAttribute(resourceName, name, pem_cert, "samlAssertion.subject"),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceFullName, "saml.external_idp_account_linking_attribute", "samlAssertion.subject"),
		),
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckBeta(t)
			acctest.PreCheckExternalIdpAccountLinking(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             sso.IdentityProvider_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// Full: set an override
			fullStep,
			{
				Config:  testAccIdentityProviderConfig_SAML_ExternalIdpAccountLinkingAttribute(resourceName, name, pem_cert, "providerAttributes.email"),
				Destroy: true,
			},
			// Restore the protocol default explicitly
			defaultStep,
			// Change
			fullStep,
			// Remove the attribute from the configuration: the protocol default
			// must be restored
			{
				Config: testAccIdentityProviderConfig_SAML_Minimal(resourceName, name, pem_cert),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceFullName, "saml.external_idp_account_linking_attribute", "samlAssertion.subject"),
				),
			},
			// Re-set an override afterwards to confirm the toggle works both ways
			fullStep,
			defaultStep,
			// Test importing the resource
			{
				ResourceName: resourceFullName,
				ImportStateIdFunc: func() resource.ImportStateIdFunc {
					return func(s *terraform.State) (string, error) {
						rs, ok := s.RootModule().Resources[resourceFullName]
						if !ok {
							return "", fmt.Errorf("resource not found: %s", resourceFullName)
						}

						return fmt.Sprintf("%s/%s", rs.Primary.Attributes["environment_id"], rs.Primary.ID), nil
					}
				}(),
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Bad parameters: value must be prefixed with `providerAttributes.` (or the SAML default)
			{
				Config:      testAccIdentityProviderConfig_SAML_ExternalIdpAccountLinkingAttribute(resourceName, name, pem_cert, "email"),
				ExpectError: regexp.MustCompile("must be prefixed with"),
			},
			// Revert to a clean config so the post-test destroy succeeds
			{
				Config: testAccIdentityProviderConfig_SAML_ExternalIdpAccountLinkingAttribute(resourceName, name, pem_cert, "samlAssertion.subject"),
			},
		},
	})
}

func testAccIdentityProviderConfig_OIDC_ExternalIdpAccountLinkingAttribute(resourceName, name, attribute string) string {
	return fmt.Sprintf(`
data "pingone_environment" "flagged_test" {
  environment_id = "%[4]s"
}

resource "pingone_identity_provider" "%[2]s" {
  environment_id = data.pingone_environment.flagged_test.id
  name           = "%[3]s"

  openid_connect = {
    authorization_endpoint                 = "https://www.pingidentity.com/authz"
    client_id                              = "dummyclientid1"
    client_secret                          = "dummyclientsecret1"
    issuer                                 = "https://www.pingidentity.com/issuer"
    jwks_endpoint                          = "https://www.pingidentity.com/jwks"
    scopes                                 = ["openid"]
    token_endpoint                         = "https://www.pingidentity.com/token"
    external_idp_account_linking_attribute = "%[1]s"
  }
}
	`, attribute, resourceName, name, os.Getenv("PINGONE_ENVIRONMENT_ID"))
}

func testAccIdentityProviderConfig_OIDC_Minimal(resourceName, name string) string {
	return fmt.Sprintf(`
data "pingone_environment" "flagged_test" {
  environment_id = "%[3]s"
}

resource "pingone_identity_provider" "%[1]s" {
  environment_id = data.pingone_environment.flagged_test.id
  name           = "%[2]s"

  openid_connect = {
    authorization_endpoint = "https://www.pingidentity.com/authz"
    client_id              = "dummyclientid1"
    client_secret          = "dummyclientsecret1"
    issuer                 = "https://www.pingidentity.com/issuer"
    jwks_endpoint          = "https://www.pingidentity.com/jwks"
    scopes                 = ["openid"]
    token_endpoint         = "https://www.pingidentity.com/token"
  }
}
	`, resourceName, name, os.Getenv("PINGONE_ENVIRONMENT_ID"))
}

func testAccIdentityProviderConfig_SAML_ExternalIdpAccountLinkingAttribute(resourceName, name, pem, attribute string) string {
	return fmt.Sprintf(`
data "pingone_environment" "flagged_test" {
  environment_id = "%[5]s"
}

resource "pingone_certificate" "%[2]s" {
  environment_id = data.pingone_environment.flagged_test.id

  pem_file = <<EOT
%[4]s
EOT

  usage_type = "SIGNING"
}

resource "pingone_identity_provider" "%[2]s" {
  environment_id = data.pingone_environment.flagged_test.id
  name           = "%[3]s"

  saml = {
    authentication_request_signed = false
    idp_entity_id                 = "idp:%[3]s"
    sp_entity_id                  = "sp:%[3]s"
    idp_verification = {
      certificates = [
        {
          id = pingone_certificate.%[2]s.id
        }
      ]
    }
    sso_binding                            = "HTTP_POST"
    sso_endpoint                           = "https://www.pingidentity.com/sso"
    external_idp_account_linking_attribute = "%[1]s"
  }
}
	`, attribute, resourceName, name, pem, os.Getenv("PINGONE_ENVIRONMENT_ID"))
}

func testAccIdentityProviderConfig_SAML_Minimal(resourceName, name, pem string) string {
	return fmt.Sprintf(`
data "pingone_environment" "flagged_test" {
  environment_id = "%[4]s"
}

resource "pingone_certificate" "%[2]s" {
  environment_id = data.pingone_environment.flagged_test.id

  pem_file = <<EOT
%[3]s
EOT

  usage_type = "SIGNING"
}

resource "pingone_identity_provider" "%[2]s" {
  environment_id = data.pingone_environment.flagged_test.id
  name           = "%[2]s"

  saml = {
    authentication_request_signed = false
    idp_entity_id                 = "idp:%[2]s"
    sp_entity_id                  = "sp:%[2]s"
    idp_verification = {
      certificates = [
        {
          id = pingone_certificate.%[2]s.id
        }
      ]
    }
    sso_binding  = "HTTP_POST"
    sso_endpoint = "https://www.pingidentity.com/sso"
  }
}
	`, resourceName, name, pem, os.Getenv("PINGONE_ENVIRONMENT_ID"))
}
