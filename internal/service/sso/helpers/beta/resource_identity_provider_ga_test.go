// Copyright © 2026 Ping Identity Corporation

// This file relates to a beta feature described in CDI-1533 (external IdP account linking attribute)

//go:build !beta

package beta_test

import (
	"fmt"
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

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             sso.IdentityProvider_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			{
				Config: testAccIdentityProviderConfig_OIDC_ExternalIdpAccountLinkingAttributeGA(resourceName, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(resourceFullName, "openid_connect.external_idp_account_linking_attribute"),
				),
			},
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
		},
	})
}

func testAccIdentityProviderConfig_OIDC_ExternalIdpAccountLinkingAttributeGA(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s
resource "pingone_identity_provider" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[3]s"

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
	`, acctest.GenericSandboxEnvironment(), resourceName, name)
}
