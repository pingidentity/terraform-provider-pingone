// Copyright © 2026 Ping Identity Corporation

package sso

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/pingidentity/terraform-provider-pingone/internal/framework"
)

// previousExpiryOnlyToTF retains a configured expiry when the API omits the
// entire previous object. This can happen on the very first rotation when a secret
// has not yet been provisioned, so there is no previous secret for the API to return the hash for.
func previousExpiryOnlyToTF(priorPrevious types.Object) (types.Object, diag.Diagnostics) {
	nullPrevious := types.ObjectNull(ApplicationSecretPreviousTFObjectTypes)
	if priorPrevious.IsNull() || priorPrevious.IsUnknown() {
		return nullPrevious, nil
	}

	expiresAt, ok := priorPrevious.Attributes()["expires_at"]
	if !ok || expiresAt.IsNull() || expiresAt.IsUnknown() {
		return nullPrevious, nil
	}

	return types.ObjectValue(ApplicationSecretPreviousTFObjectTypes, map[string]attr.Value{
		"secret":      types.StringNull(),
		"secret_hash": types.StringNull(),
		"expires_at":  expiresAt,
		"last_used":   framework.TimeOkToTF(nil, false),
	})
}
