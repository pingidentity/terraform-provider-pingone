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
	resourceSecretUnitExpiresAt = time.Date(2026, time.December, 18, 12, 0, 0, 0, time.UTC)
	resourceSecretUnitLastUsed  = time.Date(2026, time.December, 18, 11, 0, 0, 0, time.UTC)
)

func TestResourceSecretResourceToState(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		response            *management.ResourceSecret
		priorSecret         types.String
		priorPreviousSecret types.String
		expectedSecret      types.String
		expectedSecretHash  types.String
		expectedPrevious    types.Object
	}{
		"v1 clear secrets replace priors": {
			response: resourceSecretUnitResponse(
				resourceSecretUnitStringPointer("current-clear"),
				nil,
				resourceSecretUnitPrevious(resourceSecretUnitStringPointer("previous-clear"), nil),
			),
			priorSecret:         types.StringValue("old-current"),
			priorPreviousSecret: types.StringValue("old-previous"),
			expectedSecret:      types.StringValue("current-clear"),
			expectedSecretHash:  types.StringNull(),
			expectedPrevious: resourceSecretUnitPreviousObject(
				types.StringValue("previous-clear"),
				types.StringNull(),
			),
		},
		"v2 hashes without clear secrets and null priors": {
			response: resourceSecretUnitResponse(
				nil,
				resourceSecretUnitStringPointer("sha256:current"),
				resourceSecretUnitPrevious(nil, resourceSecretUnitStringPointer("sha256:previous")),
			),
			priorSecret:         types.StringNull(),
			priorPreviousSecret: types.StringNull(),
			expectedSecret:      types.StringNull(),
			expectedSecretHash:  types.StringValue("sha256:current"),
			expectedPrevious: resourceSecretUnitPreviousObject(
				types.StringNull(),
				types.StringValue("sha256:previous"),
			),
		},
		"v2 omitted clear secrets preserve usable priors": {
			response: resourceSecretUnitResponse(
				nil,
				resourceSecretUnitStringPointer("sha256:current"),
				resourceSecretUnitPrevious(nil, resourceSecretUnitStringPointer("sha256:previous")),
			),
			priorSecret:         types.StringValue("old-current"),
			priorPreviousSecret: types.StringValue("old-previous"),
			expectedSecret:      types.StringValue("old-current"),
			expectedSecretHash:  types.StringValue("sha256:current"),
			expectedPrevious: resourceSecretUnitPreviousObject(
				types.StringValue("old-previous"),
				types.StringValue("sha256:previous"),
			),
		},
		"all asterisk secrets preserve usable priors": {
			response: resourceSecretUnitResponse(
				resourceSecretUnitStringPointer("********"),
				resourceSecretUnitStringPointer("sha256:current"),
				resourceSecretUnitPrevious(resourceSecretUnitStringPointer("********"), resourceSecretUnitStringPointer("sha256:previous")),
			),
			priorSecret:         types.StringValue("old-current"),
			priorPreviousSecret: types.StringValue("old-previous"),
			expectedSecret:      types.StringValue("old-current"),
			expectedSecretHash:  types.StringValue("sha256:current"),
			expectedPrevious: resourceSecretUnitPreviousObject(
				types.StringValue("old-previous"),
				types.StringValue("sha256:previous"),
			),
		},
		"all asterisk secrets null unusable priors": {
			response: resourceSecretUnitResponse(
				resourceSecretUnitStringPointer("********"),
				nil,
				resourceSecretUnitPrevious(resourceSecretUnitStringPointer("********"), nil),
			),
			priorSecret:         types.StringValue("********"),
			priorPreviousSecret: types.StringValue(""),
			expectedSecret:      types.StringNull(),
			expectedSecretHash:  types.StringNull(),
			expectedPrevious: resourceSecretUnitPreviousObject(
				types.StringNull(),
				types.StringNull(),
			),
		},
		"empty secrets null unknown priors": {
			response: resourceSecretUnitResponse(
				resourceSecretUnitStringPointer(""),
				nil,
				resourceSecretUnitPrevious(resourceSecretUnitStringPointer(""), nil),
			),
			priorSecret:         types.StringUnknown(),
			priorPreviousSecret: types.StringUnknown(),
			expectedSecret:      types.StringNull(),
			expectedSecretHash:  types.StringNull(),
			expectedPrevious: resourceSecretUnitPreviousObject(
				types.StringNull(),
				types.StringNull(),
			),
		},
		"absent previous returns typed null object": {
			response: resourceSecretUnitResponse(
				resourceSecretUnitStringPointer("current-clear"),
				nil,
				nil,
			),
			priorSecret:         types.StringNull(),
			priorPreviousSecret: types.StringValue("old-previous"),
			expectedSecret:      types.StringValue("current-clear"),
			expectedSecretHash:  types.StringNull(),
			expectedPrevious:    types.ObjectNull(ResourceSecretPreviousTFObjectTypes),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			model := ResourceSecretResourceModel{
				Secret: test.priorSecret,
				Previous: resourceSecretUnitPreviousObject(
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

func TestResourceSecretDataSourceToState(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		response           *management.ResourceSecret
		expectedSecret     types.String
		expectedSecretHash types.String
		expectedPrevious   types.Object
	}{
		"v1 clear secrets": {
			response: resourceSecretUnitResponse(
				resourceSecretUnitStringPointer("current-clear"),
				nil,
				resourceSecretUnitPrevious(resourceSecretUnitStringPointer("previous-clear"), nil),
			),
			expectedSecret:     types.StringValue("current-clear"),
			expectedSecretHash: types.StringNull(),
			expectedPrevious: resourceSecretUnitPreviousObject(
				types.StringValue("previous-clear"),
				types.StringNull(),
			),
		},
		"v2 omitted clear secrets null despite usable priors": {
			response: resourceSecretUnitResponse(
				nil,
				resourceSecretUnitStringPointer("sha256:current"),
				resourceSecretUnitPrevious(nil, resourceSecretUnitStringPointer("sha256:previous")),
			),
			expectedSecret:     types.StringNull(),
			expectedSecretHash: types.StringValue("sha256:current"),
			expectedPrevious: resourceSecretUnitPreviousObject(
				types.StringNull(),
				types.StringValue("sha256:previous"),
			),
		},
		"all asterisk clear secrets null despite usable priors": {
			response: resourceSecretUnitResponse(
				resourceSecretUnitStringPointer("********"),
				nil,
				resourceSecretUnitPrevious(resourceSecretUnitStringPointer("********"), nil),
			),
			expectedSecret:     types.StringNull(),
			expectedSecretHash: types.StringNull(),
			expectedPrevious: resourceSecretUnitPreviousObject(
				types.StringNull(),
				types.StringNull(),
			),
		},
		"empty clear secrets null despite usable priors": {
			response: resourceSecretUnitResponse(
				resourceSecretUnitStringPointer(""),
				nil,
				resourceSecretUnitPrevious(resourceSecretUnitStringPointer(""), nil),
			),
			expectedSecret:     types.StringNull(),
			expectedSecretHash: types.StringNull(),
			expectedPrevious: resourceSecretUnitPreviousObject(
				types.StringNull(),
				types.StringNull(),
			),
		},
		"absent previous returns typed null object": {
			response: resourceSecretUnitResponse(
				resourceSecretUnitStringPointer("current-clear"),
				resourceSecretUnitStringPointer("sha256:current"),
				nil,
			),
			expectedSecret:     types.StringValue("current-clear"),
			expectedSecretHash: types.StringValue("sha256:current"),
			expectedPrevious:   types.ObjectNull(ResourceSecretPreviousTFObjectTypes),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			model := ResourceSecretDataSourceModel{
				Secret:     types.StringValue("prior-current"),
				SecretHash: types.StringValue("stale-hash"),
				Previous: resourceSecretUnitPreviousObject(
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

func resourceSecretUnitResponse(secret, secretHash *string, previous *management.ResourceSecretPrevious) *management.ResourceSecret {
	environmentID := "9c052a8a-14be-44e4-8f07-2662569994ce"
	return &management.ResourceSecret{
		Environment: &management.ObjectEnvironment{Id: &environmentID},
		Secret:      secret,
		SecretHash:  secretHash,
		Previous:    previous,
	}
}

func resourceSecretUnitPrevious(secret, secretHash *string) *management.ResourceSecretPrevious {
	return &management.ResourceSecretPrevious{
		Secret:     secret,
		SecretHash: secretHash,
		ExpiresAt:  resourceSecretUnitExpiresAt,
		LastUsed:   &resourceSecretUnitLastUsed,
	}
}

func resourceSecretUnitPreviousObject(secret, secretHash types.String) types.Object {
	return types.ObjectValueMust(ResourceSecretPreviousTFObjectTypes, map[string]attr.Value{
		"secret":      secret,
		"secret_hash": secretHash,
		"expires_at":  timetypes.NewRFC3339TimeValue(resourceSecretUnitExpiresAt),
		"last_used":   timetypes.NewRFC3339TimeValue(resourceSecretUnitLastUsed),
	})
}

func resourceSecretUnitStringPointer(value string) *string {
	return &value
}
