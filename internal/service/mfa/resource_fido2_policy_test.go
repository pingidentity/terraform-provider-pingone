// Copyright © 2026 Ping Identity Corporation

package mfa_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	legacymfa "github.com/pingidentity/pingone-go-sdk-legacy/mfa"
	"github.com/pingidentity/terraform-provider-pingone/internal/acctest"
	acctestlegacysdk "github.com/pingidentity/terraform-provider-pingone/internal/acctest/legacysdk"
	"github.com/pingidentity/terraform-provider-pingone/internal/acctest/service/base"
	baselegacysdk "github.com/pingidentity/terraform-provider-pingone/internal/acctest/service/base/legacysdk"
	"github.com/pingidentity/terraform-provider-pingone/internal/acctest/service/mfa"
	client "github.com/pingidentity/terraform-provider-pingone/internal/client"
	"github.com/pingidentity/terraform-provider-pingone/internal/verify"
)

func TestAccFIDO2Policy_RemovalDrift(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_mfa_fido2_policy.%s", resourceName)

	environmentName := acctest.ResourceNameGenEnvironment()

	name := resourceName

	licenseID := os.Getenv("PINGONE_LICENSE_ID")

	var fido2PolicyID, environmentID string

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
		CheckDestroy:             mfa.FIDO2Policy_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// Configure
			{
				Config: testAccFIDO2PolicyConfig_Minimal(resourceName, name),
				Check:  mfa.FIDO2Policy_GetIDs(resourceFullName, &environmentID, &fido2PolicyID),
			},
			{
				PreConfig: func() {
					mfa.FIDO2Policy_RemovalDrift_PreConfig(ctx, p1Client.API.MFAAPIClient, t, environmentID, fido2PolicyID)
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
			},
			// Test removal of the environment
			{
				Config: testAccFIDO2PolicyConfig_NewEnv(environmentName, licenseID, resourceName, name),
				Check:  mfa.FIDO2Policy_GetIDs(resourceFullName, &environmentID, &fido2PolicyID),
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

func TestAccFIDO2Policy_NewEnv(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_mfa_fido2_policy.%s", resourceName)

	environmentName := acctest.ResourceNameGenEnvironment()

	name := resourceName

	licenseID := os.Getenv("PINGONE_LICENSE_ID")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNewEnvironment(t)
			acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             mfa.FIDO2Policy_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			{
				Config: testAccFIDO2PolicyConfig_NewEnv(environmentName, licenseID, resourceName, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(resourceFullName, "id", verify.P1ResourceIDRegexpFullString),
				),
			},
		},
	})
}

func TestAccFIDO2Policy_GeneratedPoliciesDefaultPreserved(t *testing.T) {
	t.Parallel()

	environmentName := acctest.ResourceNameGenEnvironment()
	environmentFullName := fmt.Sprintf("pingone_environment.%s", environmentName)
	passkeysResourceName := fmt.Sprintf("pingone_mfa_fido2_policy.%s_passkeys", environmentName)
	securityKeysResourceName := fmt.Sprintf("pingone_mfa_fido2_policy.%s_security_keys", environmentName)

	licenseID := os.Getenv("PINGONE_LICENSE_ID")

	var environmentID, passkeysPolicyID, securityKeysPolicyID string

	var p1Client *client.Client
	ctx := context.Background()

	discoverGeneratedPolicies := func() {
		if environmentID == "" {
			t.Fatal("Cannot discover generated FIDO2 policies before the test environment ID is available")
		}

		passkeysPolicyID = testAccFIDO2PolicyGeneratedPolicyID(ctx, p1Client.API.MFAAPIClient, t, environmentID, "Passkeys", true)
		securityKeysPolicyID = testAccFIDO2PolicyGeneratedPolicyID(ctx, p1Client.API.MFAAPIClient, t, environmentID, "Security Keys", false)
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNewEnvironment(t)
			acctest.PreCheckNoBeta(t)
			p1Client = acctestlegacysdk.PreCheckTestClient(ctx, t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             mfa.FIDO2Policy_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			{
				Config: acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID),
				Check:  base.Environment_GetIDs(environmentFullName, &environmentID),
			},
			{
				PreConfig:          discoverGeneratedPolicies,
				Config:             testAccFIDO2PolicyConfig_GeneratedPasskeys(environmentName, licenseID, "Generated Passkeys policy"),
				ResourceName:       passkeysResourceName,
				ImportState:        true,
				ImportStateIdFunc:  testAccFIDO2PolicyGeneratedImportID(&environmentID, &passkeysPolicyID),
				ImportStatePersist: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(passkeysResourceName, "default", "true"),
				),
			},
			{
				Config: testAccFIDO2PolicyConfig_GeneratedPasskeys(environmentName, licenseID, "Updated generated Passkeys policy"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(passkeysResourceName, "description", "Updated generated Passkeys policy"),
					resource.TestCheckResourceAttr(passkeysResourceName, "default", "true"),
					testAccFIDO2PolicyCheckRemoteDefault(ctx, &p1Client, &environmentID, &passkeysPolicyID, true),
				),
			},
			{
				Config:             testAccFIDO2PolicyConfig_GeneratedPasskeys(environmentName, licenseID, "Updated generated Passkeys policy"),
				ExpectNonEmptyPlan: false,
				Check:              testAccFIDO2PolicyCheckRemoteDefault(ctx, &p1Client, &environmentID, &passkeysPolicyID, true),
			},
			{
				Config:             testAccFIDO2PolicyConfig_GeneratedSecurityKeys(environmentName, licenseID, "Generated Security Keys policy"),
				ResourceName:       securityKeysResourceName,
				ImportState:        true,
				ImportStateIdFunc:  testAccFIDO2PolicyGeneratedImportID(&environmentID, &securityKeysPolicyID),
				ImportStatePersist: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(securityKeysResourceName, "default", "false"),
				),
			},
			{
				Config: testAccFIDO2PolicyConfig_GeneratedSecurityKeys(environmentName, licenseID, "Updated generated Security Keys policy"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(securityKeysResourceName, "description", "Updated generated Security Keys policy"),
					resource.TestCheckResourceAttr(securityKeysResourceName, "default", "false"),
					testAccFIDO2PolicyCheckRemoteDefault(ctx, &p1Client, &environmentID, &passkeysPolicyID, true),
					testAccFIDO2PolicyCheckRemoteDefault(ctx, &p1Client, &environmentID, &securityKeysPolicyID, false),
				),
			},
			{
				Config:             testAccFIDO2PolicyConfig_GeneratedSecurityKeys(environmentName, licenseID, "Updated generated Security Keys policy"),
				ExpectNonEmptyPlan: false,
				Check: resource.ComposeTestCheckFunc(
					testAccFIDO2PolicyCheckRemoteDefault(ctx, &p1Client, &environmentID, &passkeysPolicyID, true),
					testAccFIDO2PolicyCheckRemoteDefault(ctx, &p1Client, &environmentID, &securityKeysPolicyID, false),
				),
			},
		},
	})
}

func TestAccFIDO2Policy_CredentialMediation(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_mfa_fido2_policy.%s", resourceName)

	name := resourceName

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             mfa.FIDO2Policy_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			{
				Config: testAccFIDO2PolicyConfig_CredentialMediation(resourceName, name, "CONDITIONAL", "Conditional passkey creation"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(resourceFullName, "id", verify.P1ResourceIDRegexpFullString),
					resource.TestCheckResourceAttr(resourceFullName, "credential_mediation", "CONDITIONAL"),
					resource.TestCheckResourceAttr(resourceFullName, "user_verification.option", "DISCOURAGED"),
				),
			},
			{
				Config: testAccFIDO2PolicyConfig_CredentialMediation(resourceName, name, "CONDITIONAL", "Updated description"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceFullName, "description", "Updated description"),
					resource.TestCheckResourceAttr(resourceFullName, "credential_mediation", "CONDITIONAL"),
				),
			},
			testAccFIDO2PolicyImportStateStep(resourceFullName),
		},
	})
}

func TestAccFIDO2Policy_EnterpriseAttestation(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_mfa_fido2_policy.%s", resourceName)
	customAttributeName := fmt.Sprintf("deviceIdentifier%s", acctest.ResourceNameGen())

	environmentName := acctest.ResourceNameGenEnvironment()
	name := resourceName
	licenseID := os.Getenv("PINGONE_LICENSE_ID")

	check := resource.ComposeTestCheckFunc(
		resource.TestMatchResourceAttr(resourceFullName, "id", verify.P1ResourceIDRegexpFullString),
		resource.TestCheckResourceAttr(resourceFullName, "attestation_requirements", "ENTERPRISE"),
		resource.TestCheckResourceAttr(resourceFullName, "ea_unique_identifier_attribute.name", customAttributeName),
		resource.TestCheckResourceAttr(resourceFullName, "mds_authenticators_requirements.option", "CERTIFIED"),
	)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNewEnvironment(t)
			acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             mfa.FIDO2Policy_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			{
				Config: testAccFIDO2PolicyConfig_EnterpriseAttestation(environmentName, licenseID, resourceName, name, customAttributeName, "Enterprise attestation"),
				Check:  check,
			},
			{
				Config: testAccFIDO2PolicyConfig_EnterpriseAttestation(environmentName, licenseID, resourceName, name, customAttributeName, "Updated enterprise attestation"),
				Check: resource.ComposeTestCheckFunc(
					check,
					resource.TestCheckResourceAttr(resourceFullName, "description", "Updated enterprise attestation"),
				),
			},
			testAccFIDO2PolicyImportStateStep(resourceFullName),
		},
	})
}

func TestAccFIDO2Policy_Full(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_mfa_fido2_policy.%s", resourceName)

	name := resourceName

	fullCheck := resource.ComposeTestCheckFunc(
		resource.TestMatchResourceAttr(resourceFullName, "id", verify.P1ResourceIDRegexpFullString),
		resource.TestMatchResourceAttr(resourceFullName, "environment_id", verify.P1ResourceIDRegexpFullString),
		resource.TestCheckResourceAttr(resourceFullName, "name", name),
		resource.TestCheckResourceAttr(resourceFullName, "description", "Test FIDO policy"),
		resource.TestCheckResourceAttr(resourceFullName, "default", "false"),
		resource.TestCheckResourceAttr(resourceFullName, "aggregate_devices", "true"),
		resource.TestCheckResourceAttr(resourceFullName, "credential_mediation", "OPTIONAL"),
		resource.TestCheckResourceAttr(resourceFullName, "attestation_requirements", "DIRECT"),
		resource.TestCheckResourceAttr(resourceFullName, "authenticator_attachment", "BOTH"),
		resource.TestCheckResourceAttr(resourceFullName, "backup_eligibility.allow", "true"),
		resource.TestCheckResourceAttr(resourceFullName, "backup_eligibility.enforce_during_authentication", "false"),
		resource.TestCheckResourceAttr(resourceFullName, "device_display_name", "Test Device Max"),
		resource.TestCheckResourceAttr(resourceFullName, "discoverable_credentials", "PREFERRED"),
		resource.TestCheckResourceAttr(resourceFullName, "mds_authenticators_requirements.allowed_authenticator_ids.#", "3"),
		resource.TestCheckTypeSetElemAttr(resourceFullName, "mds_authenticators_requirements.allowed_authenticator_ids.*", "authenticator_id_1"),
		resource.TestCheckTypeSetElemAttr(resourceFullName, "mds_authenticators_requirements.allowed_authenticator_ids.*", "authenticator_id_2"),
		resource.TestCheckTypeSetElemAttr(resourceFullName, "mds_authenticators_requirements.allowed_authenticator_ids.*", "authenticator_id_3"),
		resource.TestCheckResourceAttr(resourceFullName, "mds_authenticators_requirements.enforce_during_authentication", "true"),
		resource.TestCheckResourceAttr(resourceFullName, "mds_authenticators_requirements.option", "SPECIFIC"),
		resource.TestCheckResourceAttr(resourceFullName, "public_key_credential_hints.#", "3"),
		resource.TestCheckResourceAttr(resourceFullName, "public_key_credential_hints.0", "SECURITY_KEY"),
		resource.TestCheckResourceAttr(resourceFullName, "public_key_credential_hints.1", "CLIENT_DEVICE"),
		resource.TestCheckResourceAttr(resourceFullName, "public_key_credential_hints.2", "HYBRID"),
		resource.TestCheckResourceAttr(resourceFullName, "relying_party_id", "pingidentity.com"),
		resource.TestCheckResourceAttr(resourceFullName, "user_display_name_attributes.attributes.#", "3"),
		resource.TestCheckResourceAttr(resourceFullName, "user_display_name_attributes.attributes.0.name", "email"),
		resource.TestCheckResourceAttr(resourceFullName, "user_display_name_attributes.attributes.1.name", "name"),
		resource.TestCheckResourceAttr(resourceFullName, "user_display_name_attributes.attributes.1.sub_attributes.#", "2"),
		resource.TestCheckResourceAttr(resourceFullName, "user_display_name_attributes.attributes.1.sub_attributes.0.name", "given"),
		resource.TestCheckResourceAttr(resourceFullName, "user_display_name_attributes.attributes.1.sub_attributes.1.name", "family"),
		resource.TestCheckResourceAttr(resourceFullName, "user_display_name_attributes.attributes.2.name", "username"),
		resource.TestCheckResourceAttr(resourceFullName, "user_display_name_attributes.suffix", "ORG_NAME_AND_ENV_NAME"),
		resource.TestCheckResourceAttr(resourceFullName, "user_presence_timeout.duration", "60"),
		resource.TestCheckResourceAttr(resourceFullName, "user_presence_timeout.time_unit", "SECONDS"),
		resource.TestCheckResourceAttr(resourceFullName, "user_verification.enforce_during_authentication", "true"),
		resource.TestCheckResourceAttr(resourceFullName, "user_verification.option", "REQUIRED"),
		resource.TestCheckResourceAttr(resourceFullName, "user_verification.pin_requirement.option", "OPTIONAL"),
		resource.TestCheckResourceAttr(resourceFullName, "user_verification.pin_requirement.min_length", "6"),
	)

	minimalCheck := resource.ComposeTestCheckFunc(
		resource.TestMatchResourceAttr(resourceFullName, "id", verify.P1ResourceIDRegexpFullString),
		resource.TestMatchResourceAttr(resourceFullName, "environment_id", verify.P1ResourceIDRegexpFullString),
		resource.TestCheckResourceAttr(resourceFullName, "name", name),
		resource.TestCheckNoResourceAttr(resourceFullName, "description"),
		resource.TestCheckResourceAttr(resourceFullName, "default", "false"),
		resource.TestCheckResourceAttr(resourceFullName, "aggregate_devices", "false"),
		resource.TestCheckResourceAttr(resourceFullName, "credential_mediation", "OPTIONAL"),
		resource.TestCheckResourceAttr(resourceFullName, "attestation_requirements", "NONE"),
		resource.TestCheckResourceAttr(resourceFullName, "authenticator_attachment", "PLATFORM"),
		resource.TestCheckResourceAttr(resourceFullName, "backup_eligibility.allow", "false"),
		resource.TestCheckResourceAttr(resourceFullName, "backup_eligibility.enforce_during_authentication", "true"),
		resource.TestCheckResourceAttr(resourceFullName, "device_display_name", "fidoPolicy.deviceDisplayName02"),
		resource.TestCheckResourceAttr(resourceFullName, "discoverable_credentials", "DISCOURAGED"),
		resource.TestCheckResourceAttr(resourceFullName, "mds_authenticators_requirements.allowed_authenticator_ids.#", "0"),
		resource.TestCheckResourceAttr(resourceFullName, "mds_authenticators_requirements.enforce_during_authentication", "false"),
		resource.TestCheckResourceAttr(resourceFullName, "mds_authenticators_requirements.option", "NONE"),
		resource.TestCheckNoResourceAttr(resourceFullName, "public_key_credential_hints.#"),
		resource.TestCheckResourceAttr(resourceFullName, "relying_party_id", "ping-devops.com"),
		resource.TestCheckResourceAttr(resourceFullName, "user_display_name_attributes.attributes.#", "1"),
		resource.TestCheckResourceAttr(resourceFullName, "user_display_name_attributes.attributes.0.name", "username"),
		resource.TestCheckNoResourceAttr(resourceFullName, "user_display_name_attributes.suffix"),
		resource.TestCheckResourceAttr(resourceFullName, "user_presence_timeout.duration", "2"),
		resource.TestCheckResourceAttr(resourceFullName, "user_presence_timeout.time_unit", "MINUTES"),
		resource.TestCheckResourceAttr(resourceFullName, "user_verification.enforce_during_authentication", "false"),
		resource.TestCheckResourceAttr(resourceFullName, "user_verification.option", "DISCOURAGED"),
		resource.TestCheckNoResourceAttr(resourceFullName, "user_verification.pin_requirement.option"),
	)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             mfa.FIDO2Policy_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// Full
			{
				Config: testAccFIDO2PolicyConfig_Full(resourceName, name),
				Check:  fullCheck,
			},
			{
				Config:  testAccFIDO2PolicyConfig_Full(resourceName, name),
				Destroy: true,
			},
			// Minimal
			{
				Config: testAccFIDO2PolicyConfig_Minimal(resourceName, name),
				Check:  minimalCheck,
			},
			{
				Config:  testAccFIDO2PolicyConfig_Minimal(resourceName, name),
				Destroy: true,
			},
			// Change
			{
				Config: testAccFIDO2PolicyConfig_Full(resourceName, name),
				Check:  fullCheck,
			},
			{
				Config: testAccFIDO2PolicyConfig_Minimal(resourceName, name),
				Check:  minimalCheck,
			},
			{
				Config: testAccFIDO2PolicyConfig_Full(resourceName, name),
				Check:  fullCheck,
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

func TestAccFIDO2Policy_Errors(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()

	name := resourceName

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             mfa.FIDO2Policy_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			{
				Config:      testAccFIDO2PolicyConfig_ConflictedOptions_attestationRequirements(resourceName, name),
				ExpectError: regexp.MustCompile(`Invalid argument combination`),
			},
			{
				Config:      testAccFIDO2PolicyConfig_ConflictedOptions_mdsAuthenticatorsRequirements(resourceName, name),
				ExpectError: regexp.MustCompile(`Invalid argument combination`),
			},
			{
				Config:      testAccFIDO2PolicyConfig_ConflictedOptions_userDisplayNameAttributes(resourceName, name),
				ExpectError: regexp.MustCompile(`Invalid Attribute Value`),
			},
			{
				Config:      testAccFIDO2PolicyConfig_ConflictedOptions_userPresenceTimeout(resourceName, name),
				ExpectError: regexp.MustCompile(`Invalid Attribute Value`),
			},
		},
	})
}

func TestAccFIDO2Policy_BadParameters(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_mfa_fido2_policy.%s", resourceName)

	name := resourceName

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             mfa.FIDO2Policy_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// Configure
			{
				Config: testAccFIDO2PolicyConfig_Minimal(resourceName, name),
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

func testAccFIDO2PolicyGeneratedImportID(environmentID, policyID *string) resource.ImportStateIdFunc {
	return func(_ *terraform.State) (string, error) {
		if *environmentID == "" || *policyID == "" {
			return "", fmt.Errorf("environment and generated FIDO2 policy IDs must be available for import")
		}

		return fmt.Sprintf("%s/%s", *environmentID, *policyID), nil
	}
}

func testAccFIDO2PolicyGeneratedPolicyID(ctx context.Context, apiClient *legacymfa.APIClient, t *testing.T, environmentID, name string, expectedDefault bool) string {
	t.Helper()

	response, _, err := apiClient.FIDO2PolicyApi.ReadFIDO2Policies(ctx, environmentID).ExecuteInitialPage()
	if err != nil {
		t.Fatalf("Failed to discover generated FIDO2 policies: %v", err)
	}
	if response == nil {
		t.Fatal("FIDO2 policy discovery returned an empty response")
	}

	embedded, ok := response.GetEmbeddedOk()
	if !ok {
		t.Fatal("FIDO2 policy discovery response did not contain embedded policies")
	}

	policies := embedded.GetFido2Policies()
	for i := range policies {
		policy := &policies[i]
		if policy.GetName() != name {
			continue
		}

		defaultValue, ok := policy.GetDefaultOk()
		if !ok {
			t.Fatalf("Generated FIDO2 policy %q has no default classification", name)
		}
		if *defaultValue != expectedDefault {
			t.Fatalf("Generated FIDO2 policy %q has default=%t, expected %t", name, *defaultValue, expectedDefault)
		}

		policyID := policy.GetId()
		if policyID == "" {
			t.Fatalf("Generated FIDO2 policy %q has no ID", name)
		}

		return policyID
	}

	t.Fatalf("Required generated FIDO2 policy %q was not found", name)
	return ""
}

func testAccFIDO2PolicyCheckRemoteDefault(ctx context.Context, p1Client **client.Client, environmentID, policyID *string, expectedDefault bool) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		if *p1Client == nil {
			return fmt.Errorf("legacy API client is not initialized for the remote default check")
		}
		if *environmentID == "" || *policyID == "" {
			return fmt.Errorf("environment and FIDO2 policy IDs must be available for the remote default check")
		}

		policy, _, err := (*p1Client).API.MFAAPIClient.FIDO2PolicyApi.ReadOneFIDO2Policy(ctx, *environmentID, *policyID).Execute()
		if err != nil {
			return fmt.Errorf("failed to read generated FIDO2 policy %q: %w", *policyID, err)
		}
		if policy == nil {
			return fmt.Errorf("generated FIDO2 policy %q returned an empty response", *policyID)
		}

		defaultValue, ok := policy.GetDefaultOk()
		if !ok {
			return fmt.Errorf("generated FIDO2 policy %q has no remote default classification", *policyID)
		}
		if *defaultValue != expectedDefault {
			return fmt.Errorf("generated FIDO2 policy %q has remote default=%t, expected %t", *policyID, *defaultValue, expectedDefault)
		}

		return nil
	}
}

func testAccFIDO2PolicyConfig_GeneratedPasskeys(environmentName, licenseID, description string) string {
	return fmt.Sprintf(`
			%[1]s

resource "pingone_mfa_fido2_policy" "%[2]s_passkeys" {
  environment_id = pingone_environment.%[2]s.id
  name           = "Passkeys"
  description    = %[3]q

  attestation_requirements = "NONE"
  authenticator_attachment = "BOTH"

  backup_eligibility = {
    allow                         = true
    enforce_during_authentication = true
  }

  device_display_name = "fidoPolicy.deviceDisplayName01"

  discoverable_credentials = "REQUIRED"

  mds_authenticators_requirements = {
    enforce_during_authentication = false
    option                        = "NONE"
  }

  relying_party_id = "pingone.com"

  user_display_name_attributes = {
    attributes = [
      {
        name = "email"
      },
      {
        name = "name"
        sub_attributes = [
          {
            name = "given"
          },
          {
            name = "family"
          }
        ]
      },
      {
        name = "username"
      }
    ]
  }

  user_presence_timeout = {
    duration  = 2
    time_unit = "MINUTES"
  }

  user_verification = {
    enforce_during_authentication = true
    option                        = "REQUIRED"
  }
}`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, description)
}

func testAccFIDO2PolicyConfig_GeneratedSecurityKeys(environmentName, licenseID, description string) string {
	return fmt.Sprintf(`
			%[1]s

resource "pingone_mfa_fido2_policy" "%[2]s_passkeys" {
  environment_id = pingone_environment.%[2]s.id
  name           = "Passkeys"
  description    = "Updated generated Passkeys policy"

  attestation_requirements = "NONE"
  authenticator_attachment = "BOTH"

  backup_eligibility = {
    allow                         = true
    enforce_during_authentication = true
  }

  device_display_name = "fidoPolicy.deviceDisplayName01"

  discoverable_credentials = "REQUIRED"

  mds_authenticators_requirements = {
    enforce_during_authentication = false
    option                        = "NONE"
  }

  relying_party_id = "pingone.com"

  user_display_name_attributes = {
    attributes = [
      {
        name = "email"
      },
      {
        name = "name"
        sub_attributes = [
          {
            name = "given"
          },
          {
            name = "family"
          }
        ]
      },
      {
        name = "username"
      }
    ]
  }

  user_presence_timeout = {
    duration  = 2
    time_unit = "MINUTES"
  }

  user_verification = {
    enforce_during_authentication = true
    option                        = "REQUIRED"
  }
}

resource "pingone_mfa_fido2_policy" "%[2]s_security_keys" {
  environment_id = pingone_environment.%[2]s.id
  name           = "Security Keys"
  description    = %[3]q

  attestation_requirements = "NONE"
  authenticator_attachment = "CROSS_PLATFORM"

  backup_eligibility = {
    allow                         = false
    enforce_during_authentication = true
  }

  device_display_name = "fidoPolicy.deviceDisplayName02"

  discoverable_credentials = "PREFERRED"

  mds_authenticators_requirements = {
    enforce_during_authentication = false
    option                        = "NONE"
  }

  relying_party_id = "pingone.com"

  user_display_name_attributes = {
    attributes = [
      {
        name = "email"
      },
      {
        name = "name"
        sub_attributes = [
          {
            name = "given"
          },
          {
            name = "family"
          }
        ]
      },
      {
        name = "username"
      }
    ]
  }

  user_presence_timeout = {
    duration  = 2
    time_unit = "MINUTES"
  }

  user_verification = {
    enforce_during_authentication = true
    option                        = "PREFERRED"
  }
}`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, description)
}

func testAccFIDO2PolicyConfig_NewEnv(environmentName, licenseID, resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_mfa_fido2_policy" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id
  name           = "%[3]s"

  attestation_requirements = "NONE"
  authenticator_attachment = "PLATFORM"

  backup_eligibility = {
    allow                         = false
    enforce_during_authentication = true
  }

  device_display_name = "fidoPolicy.deviceDisplayName02"

  discoverable_credentials = "DISCOURAGED"

  mds_authenticators_requirements = {
    enforce_during_authentication = false
    option                        = "NONE"
  }

  relying_party_id = "ping-devops.com"

  user_display_name_attributes = {
    attributes = [
      {
        name = "username"
      }
    ]
  }

  user_verification = {
    enforce_during_authentication = false
    option                        = "DISCOURAGED"
  }
}`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, resourceName, name)
}

func testAccFIDO2PolicyConfig_Full(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_mfa_fido2_policy" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[3]s"
  description    = "Test FIDO policy"

  aggregate_devices = true

  credential_mediation = "OPTIONAL"

  attestation_requirements = "DIRECT"
  authenticator_attachment = "BOTH"

  backup_eligibility = {
    allow                         = true
    enforce_during_authentication = false
  }

  device_display_name = "Test Device Max"

  discoverable_credentials = "PREFERRED"

  mds_authenticators_requirements = {
    allowed_authenticator_ids = [
      "authenticator_id_1",
      "authenticator_id_3",
      "authenticator_id_2",
    ]

    enforce_during_authentication = true
    option                        = "SPECIFIC"
  }

  public_key_credential_hints = [
    "SECURITY_KEY",
    "CLIENT_DEVICE",
    "HYBRID",
  ]

  relying_party_id = "pingidentity.com"

  user_display_name_attributes = {
    attributes = [
      {
        name = "email"
      },
      {
        name = "name",
        sub_attributes = [
          {
            name = "given"
          },
          {
            name = "family"
          }
        ]
      },
      {
        name = "username"
      }
    ]
    suffix = "ORG_NAME_AND_ENV_NAME"
  }

  user_presence_timeout = {
    duration  = 60
    time_unit = "SECONDS"
  }

  user_verification = {
    enforce_during_authentication = true
    option                        = "REQUIRED"

    pin_requirement = {
      option     = "OPTIONAL"
      min_length = 6
    }
  }

}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}

func testAccFIDO2PolicyConfig_Minimal(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_mfa_fido2_policy" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[3]s"

  attestation_requirements = "NONE"
  authenticator_attachment = "PLATFORM"

  backup_eligibility = {
    allow                         = false
    enforce_during_authentication = true
  }

  device_display_name = "fidoPolicy.deviceDisplayName02"

  discoverable_credentials = "DISCOURAGED"

  mds_authenticators_requirements = {
    enforce_during_authentication = false
    option                        = "NONE"
  }

  relying_party_id = "ping-devops.com"

  user_display_name_attributes = {
    attributes = [
      {
        name = "username"
      }
    ]
  }

  user_verification = {
    option = "DISCOURAGED"
  }

}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}

func testAccFIDO2PolicyConfig_CredentialMediation(resourceName, name, credentialMediation, description string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_mfa_fido2_policy" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[3]s"
  description    = "%[4]s"

  credential_mediation = "%[5]s"

  attestation_requirements = "NONE"
  authenticator_attachment = "PLATFORM"

  backup_eligibility = {
    allow                         = false
    enforce_during_authentication = true
  }

  device_display_name = "fidoPolicy.deviceDisplayName02"

  discoverable_credentials = "DISCOURAGED"

  mds_authenticators_requirements = {
    enforce_during_authentication = false
    option                        = "NONE"
  }

  relying_party_id = "ping-devops.com"

  user_display_name_attributes = {
    attributes = [
      {
        name = "username"
      }
    ]
  }

  user_verification = {
    enforce_during_authentication = false
    option                        = "DISCOURAGED"
  }

}`, acctest.GenericSandboxEnvironment(), resourceName, name, description, credentialMediation)
}

func testAccFIDO2PolicyConfig_EnterpriseAttestation(environmentName, licenseID, resourceName, name, customAttributeName, description string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_schema_attribute" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id
  name           = "%[5]s"
  display_name   = "FIDO2 device identifier"
  description    = "Custom attribute for testing enterprise attestation"
  type           = "STRING"
  unique         = false
  multivalued    = false
}

resource "pingone_mfa_fido2_policy" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id
  name           = "%[4]s"
  description    = "%[6]s"

  attestation_requirements = "ENTERPRISE"
  authenticator_attachment = "PLATFORM"

  backup_eligibility = {
    allow                         = false
    enforce_during_authentication = true
  }

  device_display_name = "fidoPolicy.deviceDisplayName02"

  discoverable_credentials = "DISCOURAGED"

  mds_authenticators_requirements = {
    enforce_during_authentication = false
    option                        = "CERTIFIED"
  }

  relying_party_id = "ping-devops.com"

  user_display_name_attributes = {
    attributes = [
      {
        name = "username"
      }
    ]
  }

  user_verification = {
    enforce_during_authentication = false
    option                        = "DISCOURAGED"
  }

  ea_unique_identifier_attribute = {
    name = pingone_schema_attribute.%[3]s.name
  }

}`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, resourceName, name, customAttributeName, description)
}

func testAccFIDO2PolicyImportStateStep(resourceFullName string) resource.TestStep {
	return resource.TestStep{
		ResourceName: resourceFullName,
		ImportStateIdFunc: func() resource.ImportStateIdFunc {
			return func(s *terraform.State) (string, error) {
				rs, ok := s.RootModule().Resources[resourceFullName]
				if !ok {
					return "", fmt.Errorf("resource not found: %q", resourceFullName)
				}

				return fmt.Sprintf("%s/%s", rs.Primary.Attributes["environment_id"], rs.Primary.ID), nil
			}
		}(),
		ImportState:       true,
		ImportStateVerify: true,
	}
}

func testAccFIDO2PolicyConfig_ConflictedOptions_attestationRequirements(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_mfa_fido2_policy" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[3]s"

  attestation_requirements = "NONE"
  authenticator_attachment = "PLATFORM"

  backup_eligibility = {
    allow                         = false
    enforce_during_authentication = true
  }

  device_display_name = "fidoPolicy.deviceDisplayName02"

  discoverable_credentials = "DISCOURAGED"

  mds_authenticators_requirements = {
    enforce_during_authentication = false
    option                        = "CERTIFIED"
  }

  relying_party_id = "ping-devops.com"

  user_display_name_attributes = {
    attributes = [
      {
        name = "username"
      }
    ]
  }

  user_verification = {
    enforce_during_authentication = false
    option                        = "DISCOURAGED"
  }

}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}

func testAccFIDO2PolicyConfig_ConflictedOptions_mdsAuthenticatorsRequirements(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_mfa_fido2_policy" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[3]s"

  attestation_requirements = "NONE"
  authenticator_attachment = "PLATFORM"

  backup_eligibility = {
    allow                         = false
    enforce_during_authentication = true
  }

  device_display_name = "fidoPolicy.deviceDisplayName02"

  discoverable_credentials = "DISCOURAGED"

  mds_authenticators_requirements = {
    allowed_authenticator_ids = [
      "authenticator_id_1",
      "authenticator_id_3",
      "authenticator_id_2",
    ]

    enforce_during_authentication = false
    option                        = "NONE"
  }

  relying_party_id = "ping-devops.com"

  user_display_name_attributes = {
    attributes = [
      {
        name = "username"
      }
    ]
  }

  user_verification = {
    enforce_during_authentication = false
    option                        = "DISCOURAGED"
  }

}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}

func testAccFIDO2PolicyConfig_ConflictedOptions_userDisplayNameAttributes(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_mfa_fido2_policy" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[3]s"

  attestation_requirements = "NONE"
  authenticator_attachment = "PLATFORM"

  backup_eligibility = {
    allow                         = false
    enforce_during_authentication = true
  }

  device_display_name = "fidoPolicy.deviceDisplayName02"

  discoverable_credentials = "DISCOURAGED"

  mds_authenticators_requirements = {
    enforce_during_authentication = false
    option                        = "NONE"
  }

  relying_party_id = "ping-devops.com"

  user_display_name_attributes = {
    attributes = [
      {
        name = "email"
      }
    ]
  }

  user_verification = {
    enforce_during_authentication = false
    option                        = "DISCOURAGED"
  }

}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}

func testAccFIDO2PolicyConfig_ConflictedOptions_userPresenceTimeout(resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_mfa_fido2_policy" "%[2]s" {
  environment_id = data.pingone_environment.general_test.id
  name           = "%[3]s"

  attestation_requirements = "NONE"
  authenticator_attachment = "PLATFORM"

  backup_eligibility = {
    allow                         = false
    enforce_during_authentication = true
  }

  device_display_name = "fidoPolicy.deviceDisplayName02"

  discoverable_credentials = "DISCOURAGED"

  mds_authenticators_requirements = {
    enforce_during_authentication = false
    option                        = "NONE"
  }

  relying_party_id = "ping-devops.com"

  user_display_name_attributes = {
    attributes = [
      {
        name = "username"
      }
    ]
  }

  user_presence_timeout = {
    duration  = 2
    time_unit = "SECONDS"
  }

  user_verification = {
    enforce_during_authentication = false
    option                        = "DISCOURAGED"
  }

}`, acctest.GenericSandboxEnvironment(), resourceName, name)
}
