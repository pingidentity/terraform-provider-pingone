// Copyright © 2026 Ping Identity Corporation

package sso_test

import (
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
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
