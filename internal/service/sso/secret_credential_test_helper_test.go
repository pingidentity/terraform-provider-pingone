// Copyright © 2026 Ping Identity Corporation

package sso_test

import (
	"fmt"
	"os"
	"strings"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/pingidentity/terraform-provider-pingone/internal/verify"
)

func secretOrHashAcceptanceCheck(resourceFullName, secretAttribute, hashAttribute string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceFullName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceFullName)
		}

		if hash := rs.Primary.Attributes[hashAttribute]; hash != "" {
			if !secretHashRegexp.MatchString(hash) {
				return fmt.Errorf("%s: expected a sha256 hash, got %q", hashAttribute, hash)
			}
			return nil
		}

		secret := rs.Primary.Attributes[secretAttribute]
		if secret == "" || strings.Trim(secret, "*") == "" {
			return fmt.Errorf("%s: expected either %s or %s, but neither was available", resourceFullName, secretAttribute, hashAttribute)
		}
		return nil
	}
}

// Secret fingerprint assertions assume hash-enabled API behavior by default.
// A nonempty opt-out is for legacy test environments that cannot supply hashes.
// It disables test assertions only; it does not change provider or API behavior.
func hashEnabledSecretTestResponse() bool {
	return os.Getenv("PINGONE_DISABLE_SECRET_API_HASH_TESTS") == ""
}

// Secret cleartext and configured retention can be unavailable from the API. Count-only
// presence changes in "previous.%" are not proof of retained credentials. All other
// attributes, including future fields and current/previous fingerprints, are compared.
var secretImportStateVerifyIgnore = []string{"secret", "previous.secret", "previous.expires_at", "previous.%"}

func secretImportIDFunc(resourceFullName, parentAttribute string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceFullName]
		if !ok {
			return "", fmt.Errorf("resource not found: %s", resourceFullName)
		}
		environmentID := rs.Primary.Attributes["environment_id"]
		parentID := rs.Primary.Attributes[parentAttribute]
		if environmentID == "" || parentID == "" {
			return "", fmt.Errorf("%s must have nonempty environment and parent identifiers", resourceFullName)
		}
		return fmt.Sprintf("%s/%s", environmentID, parentID), nil
	}
}

func previousSecretAcceptanceCheck(resourceFullName string) resource.TestCheckFunc {
	if !hashEnabledSecretTestResponse() {
		return secretOrHashAcceptanceCheck(resourceFullName, "previous.secret", "previous.secret_hash")
	}

	return func(s *terraform.State) error {
		if err := resource.TestCheckNoResourceAttr(resourceFullName, "previous.secret")(s); err != nil {
			return err
		}
		rs, ok := s.RootModule().Resources[resourceFullName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceFullName)
		}
		// No previous credential may exist yet. Omitting both secret and hash is valid.
		if hash := rs.Primary.Attributes["previous.secret_hash"]; hash != "" && !secretHashRegexp.MatchString(hash) {
			return fmt.Errorf("previous.secret_hash: expected a sha256 hash, got %q", hash)
		}
		return nil
	}
}

func previousDataSourceExpiryAcceptanceCheck(resourceFullName string) resource.TestCheckFunc {
	if !hashEnabledSecretTestResponse() {
		return resource.TestMatchResourceAttr(resourceFullName, "previous.expires_at", verify.RFC3339Regexp)
	}

	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceFullName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceFullName)
		}
		if rs.Primary.Attributes["previous.expires_at"] != "" {
			return resource.TestMatchResourceAttr(resourceFullName, "previous.expires_at", verify.RFC3339Regexp)(s)
		}
		if rs.Primary.Attributes["previous.secret_hash"] != "" {
			return fmt.Errorf("previous.expires_at must be present when previous.secret_hash is populated")
		}
		return nil
	}
}

func captureSecretImportState(resourceFullName string, before *map[string]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceFullName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceFullName)
		}
		captured := *before
		for _, name := range []string{"environment_id", "application_id", "resource_id", "secret_hash", "previous.secret_hash", "previous.expires_at"} {
			if value, ok := rs.Primary.Attributes[name]; ok {
				captured[name] = value
			}
		}
		if rs.Primary.Attributes["previous.secret_hash"] != "" || strings.Trim(rs.Primary.Attributes["previous.secret"], "*") != "" {
			captured["previous_credential_present"] = "true"
		}
		*before = captured
		return nil
	}
}

func previousInitialRetentionAcceptanceCheck(resourceFullName string) resource.TestCheckFunc {
	if hashEnabledSecretTestResponse() {
		// First secret creation has no existing credential to retain. Only the
		// configured retention expiry may remain for Terraform compatibility.
		return resource.ComposeTestCheckFunc(
			resource.TestCheckNoResourceAttr(resourceFullName, "previous.secret"),
			resource.TestCheckNoResourceAttr(resourceFullName, "previous.secret_hash"),
		)
	}
	return previousSecretAcceptanceCheck(resourceFullName)
}

func previousRetainedCredentialAcceptanceCheck(resourceFullName string) resource.TestCheckFunc {
	if hashEnabledSecretTestResponse() {
		return resource.ComposeTestCheckFunc(
			resource.TestCheckNoResourceAttr(resourceFullName, "previous.secret"),
			resource.TestMatchResourceAttr(resourceFullName, "previous.secret_hash", secretHashRegexp),
		)
	}
	return previousSecretAcceptanceCheck(resourceFullName)
}

func verifySecretImportState(resourceFullName string, before map[string]string) func([]*terraform.InstanceState) error {
	return func(imported []*terraform.InstanceState) error {
		var attributes map[string]string
		secretType := strings.Split(resourceFullName, ".")[0]
		for _, candidate := range imported {
			if candidate != nil && candidate.Ephemeral.Type == secretType {
				attributes = candidate.Attributes
				break
			}
		}
		if attributes == nil {
			return fmt.Errorf("import did not produce %s state", secretType)
		}
		for _, name := range []string{"environment_id", "application_id", "resource_id", "secret_hash", "previous.secret_hash"} {
			if attributes[name] != before[name] {
				// Hash-enabled ordinary reads may omit the previous credential and
				// its metadata. A returned previous hash must still match.
				if name == "previous.secret_hash" && hashEnabledSecretTestResponse() && attributes[name] == "" {
					continue
				}
				return fmt.Errorf("import changed public metadata %s on %s", name, resourceFullName)
			}
		}
		// Requested previous expiry is not recoverable when no previous credential exists.
		if before["previous_credential_present"] == "true" && !hashEnabledSecretTestResponse() {
			if attributes["previous.secret_hash"] == "" && strings.Trim(attributes["previous.secret"], "*") == "" {
				return fmt.Errorf("import lost the previous credential")
			}
			if attributes["previous.expires_at"] != before["previous.expires_at"] {
				return fmt.Errorf("import changed previous expiry metadata")
			}
		}
		if before["previous_credential_present"] == "true" && attributes["previous.secret_hash"] != "" && attributes["previous.expires_at"] != before["previous.expires_at"] {
			return fmt.Errorf("import changed previous expiry metadata")
		}
		if hashEnabledSecretTestResponse() && attributes["previous.secret"] != "" {
			return fmt.Errorf("import recovered unexpected previous cleartext from a hash-enabled response")
		}
		return nil
	}
}
