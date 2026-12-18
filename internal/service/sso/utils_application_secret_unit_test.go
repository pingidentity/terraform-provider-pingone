// Copyright © 2026 Ping Identity Corporation

package sso

import (
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/pingidentity/pingone-go-sdk-legacy/management"
)

var (
	applicationSecretUnitExpiresAt = time.Date(2026, time.December, 18, 12, 0, 0, 0, time.UTC)
	applicationSecretUnitLastUsed  = time.Date(2026, time.December, 18, 11, 0, 0, 0, time.UTC)
)

func TestApplicationSecretResourceToState(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		response            *management.ApplicationSecret
		priorSecret         types.String
		priorPreviousSecret types.String
		expectedSecret      types.String
		expectedSecretHash  types.String
		expectedPrevious    types.Object
	}{
		"v1 clear secrets replace priors": {
			response: applicationSecretUnitResponse(
				applicationSecretUnitStringPointer("current-clear"),
				nil,
				applicationSecretUnitPrevious(applicationSecretUnitStringPointer("previous-clear"), nil),
			),
			priorSecret:         types.StringValue("old-current"),
			priorPreviousSecret: types.StringValue("old-previous"),
			expectedSecret:      types.StringValue("current-clear"),
			expectedSecretHash:  types.StringNull(),
			expectedPrevious: applicationSecretUnitPreviousObject(
				types.StringValue("previous-clear"),
				types.StringNull(),
			),
		},
		"v2 hashes without clear secrets and null priors": {
			response: applicationSecretUnitResponse(
				nil,
				applicationSecretUnitStringPointer("sha256:current"),
				applicationSecretUnitPrevious(nil, applicationSecretUnitStringPointer("sha256:previous")),
			),
			priorSecret:         types.StringNull(),
			priorPreviousSecret: types.StringNull(),
			expectedSecret:      types.StringNull(),
			expectedSecretHash:  types.StringValue("sha256:current"),
			expectedPrevious: applicationSecretUnitPreviousObject(
				types.StringNull(),
				types.StringValue("sha256:previous"),
			),
		},
		"v2 omitted clear secrets preserve usable priors": {
			response: applicationSecretUnitResponse(
				nil,
				applicationSecretUnitStringPointer("sha256:current"),
				applicationSecretUnitPrevious(nil, applicationSecretUnitStringPointer("sha256:previous")),
			),
			priorSecret:         types.StringValue("old-current"),
			priorPreviousSecret: types.StringValue("old-previous"),
			expectedSecret:      types.StringValue("old-current"),
			expectedSecretHash:  types.StringValue("sha256:current"),
			expectedPrevious: applicationSecretUnitPreviousObject(
				types.StringValue("old-previous"),
				types.StringValue("sha256:previous"),
			),
		},
		"all asterisk secrets preserve usable priors": {
			response: applicationSecretUnitResponse(
				applicationSecretUnitStringPointer("********"),
				applicationSecretUnitStringPointer("sha256:current"),
				applicationSecretUnitPrevious(applicationSecretUnitStringPointer("********"), applicationSecretUnitStringPointer("sha256:previous")),
			),
			priorSecret:         types.StringValue("old-current"),
			priorPreviousSecret: types.StringValue("old-previous"),
			expectedSecret:      types.StringValue("old-current"),
			expectedSecretHash:  types.StringValue("sha256:current"),
			expectedPrevious: applicationSecretUnitPreviousObject(
				types.StringValue("old-previous"),
				types.StringValue("sha256:previous"),
			),
		},
		"all asterisk secrets null unusable priors": {
			response: applicationSecretUnitResponse(
				applicationSecretUnitStringPointer("********"),
				nil,
				applicationSecretUnitPrevious(applicationSecretUnitStringPointer("********"), nil),
			),
			priorSecret:         types.StringValue("********"),
			priorPreviousSecret: types.StringValue(""),
			expectedSecret:      types.StringNull(),
			expectedSecretHash:  types.StringNull(),
			expectedPrevious: applicationSecretUnitPreviousObject(
				types.StringNull(),
				types.StringNull(),
			),
		},
		"empty secrets null unknown priors": {
			response: applicationSecretUnitResponse(
				applicationSecretUnitStringPointer(""),
				nil,
				applicationSecretUnitPrevious(applicationSecretUnitStringPointer(""), nil),
			),
			priorSecret:         types.StringUnknown(),
			priorPreviousSecret: types.StringUnknown(),
			expectedSecret:      types.StringNull(),
			expectedSecretHash:  types.StringNull(),
			expectedPrevious: applicationSecretUnitPreviousObject(
				types.StringNull(),
				types.StringNull(),
			),
		},
		"absent previous returns typed null object": {
			response: applicationSecretUnitResponse(
				applicationSecretUnitStringPointer("current-clear"),
				nil,
				nil,
			),
			priorSecret:         types.StringNull(),
			priorPreviousSecret: types.StringValue("old-previous"),
			expectedSecret:      types.StringValue("current-clear"),
			expectedSecretHash:  types.StringNull(),
			expectedPrevious:    types.ObjectNull(ApplicationSecretPreviousTFObjectTypes),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			model := ApplicationSecretResourceModel{
				Secret: test.priorSecret,
				Previous: applicationSecretUnitPreviousObject(
					test.priorPreviousSecret,
					types.StringValue("stale-hash"),
				),
			}

			diags := model.toState(test.response)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			if !test.expectedSecret.Equal(model.Secret) {
				t.Errorf("unexpected secret: got %v, want %v", model.Secret, test.expectedSecret)
			}
			if !test.expectedSecretHash.Equal(model.SecretHash) {
				t.Errorf("unexpected secret hash: got %v, want %v", model.SecretHash, test.expectedSecretHash)
			}
			if !test.expectedPrevious.Equal(model.Previous) {
				t.Errorf("unexpected previous: got %v, want %v", model.Previous, test.expectedPrevious)
			}
			if model.Previous.IsNull() && !model.Previous.AttributeTypes(nil)["secret_hash"].Equal(types.StringType) {
				t.Error("null previous object does not include string secret_hash")
			}
		})
	}
}

func TestApplicationSecretDataSourceToState(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		response           *management.ApplicationSecret
		expectedSecret     types.String
		expectedSecretHash types.String
		expectedPrevious   types.Object
	}{
		"v1 clear secrets": {
			response: applicationSecretUnitResponse(
				applicationSecretUnitStringPointer("current-clear"),
				nil,
				applicationSecretUnitPrevious(applicationSecretUnitStringPointer("previous-clear"), nil),
			),
			expectedSecret:     types.StringValue("current-clear"),
			expectedSecretHash: types.StringNull(),
			expectedPrevious: applicationSecretUnitPreviousObject(
				types.StringValue("previous-clear"),
				types.StringNull(),
			),
		},
		"v2 omitted clear secrets null despite usable priors": {
			response: applicationSecretUnitResponse(
				nil,
				applicationSecretUnitStringPointer("sha256:current"),
				applicationSecretUnitPrevious(nil, applicationSecretUnitStringPointer("sha256:previous")),
			),
			expectedSecret:     types.StringNull(),
			expectedSecretHash: types.StringValue("sha256:current"),
			expectedPrevious: applicationSecretUnitPreviousObject(
				types.StringNull(),
				types.StringValue("sha256:previous"),
			),
		},
		"all asterisk clear secrets null despite usable priors": {
			response: applicationSecretUnitResponse(
				applicationSecretUnitStringPointer("********"),
				nil,
				applicationSecretUnitPrevious(applicationSecretUnitStringPointer("********"), nil),
			),
			expectedSecret:     types.StringNull(),
			expectedSecretHash: types.StringNull(),
			expectedPrevious: applicationSecretUnitPreviousObject(
				types.StringNull(),
				types.StringNull(),
			),
		},
		"empty clear secrets null despite usable priors": {
			response: applicationSecretUnitResponse(
				applicationSecretUnitStringPointer(""),
				nil,
				applicationSecretUnitPrevious(applicationSecretUnitStringPointer(""), nil),
			),
			expectedSecret:     types.StringNull(),
			expectedSecretHash: types.StringNull(),
			expectedPrevious: applicationSecretUnitPreviousObject(
				types.StringNull(),
				types.StringNull(),
			),
		},
		"absent previous returns typed null object": {
			response: applicationSecretUnitResponse(
				applicationSecretUnitStringPointer("current-clear"),
				applicationSecretUnitStringPointer("sha256:current"),
				nil,
			),
			expectedSecret:     types.StringValue("current-clear"),
			expectedSecretHash: types.StringValue("sha256:current"),
			expectedPrevious:   types.ObjectNull(ApplicationSecretPreviousTFObjectTypes),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			model := ApplicationSecretDataSourceModel{
				Secret:     types.StringValue("prior-current"),
				SecretHash: types.StringValue("stale-hash"),
				Previous: applicationSecretUnitPreviousObject(
					types.StringValue("prior-previous"),
					types.StringValue("stale-previous-hash"),
				),
			}

			diags := model.toState(test.response)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			if !test.expectedSecret.Equal(model.Secret) {
				t.Errorf("unexpected secret: got %v, want %v", model.Secret, test.expectedSecret)
			}
			if !test.expectedSecretHash.Equal(model.SecretHash) {
				t.Errorf("unexpected secret hash: got %v, want %v", model.SecretHash, test.expectedSecretHash)
			}
			if !test.expectedPrevious.Equal(model.Previous) {
				t.Errorf("unexpected previous: got %v, want %v", model.Previous, test.expectedPrevious)
			}
		})
	}
}

func applicationSecretUnitResponse(secret, secretHash *string, previous *management.ApplicationSecretPrevious) *management.ApplicationSecret {
	environmentID := "9c052a8a-14be-44e4-8f07-2662569994ce"
	return &management.ApplicationSecret{
		Environment: &management.ObjectEnvironment{Id: &environmentID},
		Secret:      secret,
		SecretHash:  secretHash,
		Previous:    previous,
	}
}

func applicationSecretUnitPrevious(secret, secretHash *string) *management.ApplicationSecretPrevious {
	return &management.ApplicationSecretPrevious{
		Secret:     secret,
		SecretHash: secretHash,
		ExpiresAt:  applicationSecretUnitExpiresAt,
		LastUsed:   &applicationSecretUnitLastUsed,
	}
}

func applicationSecretUnitPreviousObject(secret, secretHash types.String) types.Object {
	return types.ObjectValueMust(ApplicationSecretPreviousTFObjectTypes, map[string]attr.Value{
		"secret":      secret,
		"secret_hash": secretHash,
		"expires_at":  timetypes.NewRFC3339TimeValue(applicationSecretUnitExpiresAt),
		"last_used":   timetypes.NewRFC3339TimeValue(applicationSecretUnitLastUsed),
	})
}

func applicationSecretUnitStringPointer(value string) *string {
	return &value
}
