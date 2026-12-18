// Copyright © 2026 Ping Identity Corporation

package davinci

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/pingidentity/pingone-go-client/pingone"
)

func TestDavinciApplicationResourceCredentialPrecedence(t *testing.T) {
	t.Parallel()

	masked := "********"
	empty := ""
	clear := "new-clear-value"
	tests := []struct {
		name     string
		apiValue *string
		prior    types.String
		expected types.String
	}{
		{name: "clear response wins", apiValue: &clear, prior: types.StringValue("old-clear-value"), expected: types.StringValue(clear)},
		{name: "nil response retains clear prior", prior: types.StringValue("old-clear-value"), expected: types.StringValue("old-clear-value")},
		{name: "empty response retains clear prior", apiValue: &empty, prior: types.StringValue("old-clear-value"), expected: types.StringValue("old-clear-value")},
		{name: "masked response retains clear prior", apiValue: &masked, prior: types.StringValue("old-clear-value"), expected: types.StringValue("old-clear-value")},
		{name: "unknown prior becomes null", apiValue: &masked, prior: types.StringUnknown(), expected: types.StringNull()},
		{name: "null prior remains null", prior: types.StringNull(), expected: types.StringNull()},
		{name: "empty prior becomes null", prior: types.StringValue(""), expected: types.StringNull()},
		{name: "masked prior becomes null", prior: types.StringValue(masked), expected: types.StringNull()},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			model := testDavinciApplicationResourceModel()
			response := testDavinciApplicationResponse(test.apiValue, test.apiValue)
			diags := model.readClientResponse(response, test.prior, test.prior)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}

			assertDavinciApplicationCredential(t, model.ApiKey, "value", test.expected)
			assertDavinciApplicationCredential(t, model.Oauth, "client_secret", test.expected)
		})
	}
}

func TestDavinciApplicationCreateDoesNotRetainPlannedCredentials(t *testing.T) {
	t.Parallel()

	masked := "********"
	model := testDavinciApplicationResourceModel()
	response := testDavinciApplicationResponse(&masked, &masked)

	// Create passes null priors even when the plan carries usable-looking credentials.
	diags := model.readClientResponse(response, types.StringNull(), types.StringNull())
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	assertDavinciApplicationCredential(t, model.ApiKey, "value", types.StringNull())
	assertDavinciApplicationCredential(t, model.Oauth, "client_secret", types.StringNull())
}

func TestDavinciApplicationRotationCredentialPrecedence(t *testing.T) {
	t.Parallel()

	masked := "********"
	clear := "new-clear-value"
	tests := []struct {
		name          string
		responseValue *string
		prior         types.String
		expected      types.String
	}{
		{name: "ordinary read retains prior", responseValue: &masked, prior: types.StringValue("old-clear-value"), expected: types.StringValue("old-clear-value")},
		{name: "rotation does not retain prior", responseValue: &masked, prior: types.StringNull(), expected: types.StringNull()},
		{name: "rotation uses clear response", responseValue: &clear, prior: types.StringNull(), expected: types.StringValue(clear)},
		{name: "rotation nil parent does not retain prior", responseValue: nil, prior: types.StringNull(), expected: types.StringNull()},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := testDavinciApplicationResponse(test.responseValue, test.responseValue)
			if test.name == "rotation nil parent does not retain prior" {
				response.ApiKey = nil
				response.Oauth = nil
			}

			keyModel := davinciApplicationKeyResourceModel{ApiKey: testDavinciApplicationApiKeyObject(types.StringValue("old-clear-value"))}
			keyDiags := keyModel.readClientResponse(response, test.prior)
			if keyDiags.HasError() {
				t.Fatalf("unexpected key diagnostics: %v", keyDiags)
			}
			assertDavinciApplicationCredential(t, keyModel.ApiKey, "value", test.expected)

			secretModel := davinciApplicationSecretResourceModel{Oauth: testDavinciApplicationSecretObject(types.StringValue("old-clear-value"))}
			secretDiags := secretModel.readClientResponse(response, test.prior)
			if secretDiags.HasError() {
				t.Fatalf("unexpected secret diagnostics: %v", secretDiags)
			}
			assertDavinciApplicationCredential(t, secretModel.Oauth, "client_secret", test.expected)
		})
	}
}

func TestDavinciApplicationResourceNilParents(t *testing.T) {
	t.Parallel()

	apiKeyAttrTypes := testDavinciApplicationApiKeyAttrTypes()
	oauthAttrTypes := testDavinciApplicationOauthAttrTypes()
	response := testDavinciApplicationResponse(nil, nil)
	response.ApiKey = nil
	response.Oauth = nil

	t.Run("known planned parents preserve metadata and clear values", func(t *testing.T) {
		model := testDavinciApplicationResourceModel()
		model.ApiKey = testDavinciApplicationApiKeyObject(types.StringValue("old-key"))
		model.Oauth = testDavinciApplicationOauthObject(types.StringValue("old-secret"))
		diags := model.readClientResponse(response, types.StringValue("old-key"), types.StringValue("old-secret"))
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}

		if got := model.ApiKey.Attributes()["enabled"].(types.Bool); !got.Equal(types.BoolValue(true)) {
			t.Fatalf("expected planned api_key.enabled to be preserved, got %v", got)
		}
		assertDavinciApplicationCredential(t, model.ApiKey, "value", types.StringValue("old-key"))
		if got := model.Oauth.Attributes()["enforce_signed_request_openid"].(types.Bool); !got.Equal(types.BoolValue(false)) {
			t.Fatalf("expected planned OAuth metadata to be preserved, got %v", got)
		}
		assertDavinciApplicationCredential(t, model.Oauth, "client_secret", types.StringValue("old-secret"))
	})

	t.Run("create normalizes unavailable credentials without prior fallback", func(t *testing.T) {
		model := testDavinciApplicationResourceModel()
		diags := model.readClientResponse(response, types.StringNull(), types.StringNull())
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		if model.ApiKey.IsNull() || model.Oauth.IsNull() {
			t.Fatal("expected known planned parent objects to be preserved")
		}
		assertDavinciApplicationCredential(t, model.ApiKey, "value", types.StringNull())
		assertDavinciApplicationCredential(t, model.Oauth, "client_secret", types.StringNull())
	})

	t.Run("unknown import parents are typed null", func(t *testing.T) {
		model := davinciApplicationResourceModel{
			ApiKey: types.ObjectUnknown(apiKeyAttrTypes),
			Oauth:  types.ObjectUnknown(oauthAttrTypes),
		}
		diags := model.readClientResponse(response, types.StringNull(), types.StringNull())
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		if !model.ApiKey.Equal(types.ObjectNull(apiKeyAttrTypes)) {
			t.Fatalf("expected typed-null api_key, got %#v", model.ApiKey)
		}
		if !model.Oauth.Equal(types.ObjectNull(oauthAttrTypes)) {
			t.Fatalf("expected typed-null oauth, got %#v", model.Oauth)
		}
	})
}

func TestDavinciApplicationDataSourceCredentials(t *testing.T) {
	t.Parallel()

	masked := "********"
	clear := "clear-value"
	tests := []struct {
		name          string
		responseValue *string
		expected      types.String
	}{
		{name: "clear response", responseValue: &clear, expected: types.StringValue(clear)},
		{name: "nil response value", expected: types.StringNull()},
		{name: "masked response value", responseValue: &masked, expected: types.StringNull()},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			model := davinciApplicationDataSourceModel{}
			response := testDavinciApplicationResponse(test.responseValue, test.responseValue)
			diags := model.readClientResponse(response)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			assertDavinciApplicationCredential(t, model.ApiKey, "value", test.expected)
			assertDavinciApplicationCredential(t, model.Oauth, "client_secret", test.expected)
			if got := model.ApiKey.Attributes()["enabled"].(types.Bool); !got.Equal(types.BoolValue(true)) {
				t.Fatalf("expected nonsecret API key metadata to be preserved, got %v", got)
			}
			if got := model.Oauth.Attributes()["sp_jwks_url"].(types.String); !got.Equal(types.StringValue("https://example.com/jwks")) {
				t.Fatalf("expected nonsecret OAuth metadata to be preserved, got %v", got)
			}
		})
	}

	t.Run("nil parents are object null", func(t *testing.T) {
		model := davinciApplicationDataSourceModel{}
		response := testDavinciApplicationResponse(nil, nil)
		response.ApiKey = nil
		response.Oauth = nil
		diags := model.readClientResponse(response)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		if !model.ApiKey.IsNull() || !model.Oauth.IsNull() {
			t.Fatalf("expected null parents, got api_key=%#v oauth=%#v", model.ApiKey, model.Oauth)
		}
		if len(model.ApiKey.AttributeTypes(context.Background())) == 0 || len(model.Oauth.AttributeTypes(context.Background())) == 0 {
			t.Fatal("expected null parents to retain their attribute types")
		}
	})
}

func TestDavinciApplicationsDataSourceCollectionCredentials(t *testing.T) {
	t.Parallel()

	masked := "********"
	clear := "clear-value"
	response := &pingone.DaVinciApplicationCollectionResponse{
		Embedded: pingone.DaVinciApplicationCollectionResponseEmbedded{
			DavinciApplications: []pingone.DaVinciApplicationResponse{
				{Id: "nil-parents", Name: "nil-parents"},
				*testDavinciApplicationResponse(&clear, &clear),
				*testDavinciApplicationResponse(&masked, &masked),
			},
		},
	}
	response.Embedded.DavinciApplications[1].Id = "clear"
	response.Embedded.DavinciApplications[2].Id = "masked"

	model := davinciApplicationsDataSourceModel{}
	diags := model.readClientResponse(response)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	elements := model.DavinciApplications.Elements()
	if len(elements) != 3 {
		t.Fatalf("expected three collection elements, got %d", len(elements))
	}

	byID := make(map[string]types.Object, len(elements))
	for _, element := range elements {
		object := element.(types.Object)
		byID[object.Attributes()["id"].(types.String).ValueString()] = object
	}
	if !byID["nil-parents"].Attributes()["api_key"].(types.Object).IsNull() || !byID["nil-parents"].Attributes()["oauth"].(types.Object).IsNull() {
		t.Fatal("expected nil-parent collection objects to be null")
	}
	assertDavinciApplicationCredential(t, byID["clear"].Attributes()["api_key"].(types.Object), "value", types.StringValue(clear))
	assertDavinciApplicationCredential(t, byID["clear"].Attributes()["oauth"].(types.Object), "client_secret", types.StringValue(clear))
	assertDavinciApplicationCredential(t, byID["masked"].Attributes()["api_key"].(types.Object), "value", types.StringNull())
	assertDavinciApplicationCredential(t, byID["masked"].Attributes()["oauth"].(types.Object), "client_secret", types.StringNull())
}

func TestDavinciApplicationBuildPutAfterCreateNilParents(t *testing.T) {
	t.Parallel()

	clear := "response-credential-must-not-be-sent"
	tests := []struct {
		name          string
		model         davinciApplicationResourceModel
		response      *pingone.DaVinciApplicationResponse
		expectEnabled *bool
	}{
		{
			name:          "nil response parents and known plan use request overlays",
			model:         testDavinciApplicationResourceModel(),
			response:      &pingone.DaVinciApplicationResponse{Id: "id", Name: "response-name"},
			expectEnabled: boolPointer(true),
		},
		{
			name: "nil response parents and unknown plan remain safe",
			model: davinciApplicationResourceModel{
				Name:   types.StringValue("planned-name"),
				ApiKey: types.ObjectUnknown(testDavinciApplicationApiKeyAttrTypes()),
				Oauth:  types.ObjectUnknown(testDavinciApplicationOauthAttrTypes()),
			},
			response: &pingone.DaVinciApplicationResponse{Id: "id", Name: "response-name"},
		},
		{
			name:          "response credentials are excluded",
			model:         testDavinciApplicationResourceModel(),
			response:      testDavinciApplicationResponse(&clear, &clear),
			expectEnabled: boolPointer(true),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request, diags := test.model.buildClientStructPutAfterCreate(test.response)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			planHasParents := !test.model.ApiKey.IsNull() && !test.model.ApiKey.IsUnknown()
			responseHasParents := test.response != nil && test.response.ApiKey != nil && test.response.Oauth != nil
			if planHasParents || responseHasParents {
				if request.ApiKey == nil || request.Oauth == nil {
					t.Fatal("expected request parents from response or plan")
				}
			} else if request.ApiKey != nil || request.Oauth != nil {
				t.Fatalf("expected absent request parents, got apiKey=%#v oauth=%#v", request.ApiKey, request.Oauth)
			}
			if request.ApiKey != nil {
				if test.expectEnabled == nil {
					if request.ApiKey.Enabled != nil {
						t.Fatalf("expected no enabled overlay, got %v", *request.ApiKey.Enabled)
					}
				} else if request.ApiKey.Enabled == nil || *request.ApiKey.Enabled != *test.expectEnabled {
					t.Fatalf("unexpected enabled value: %v", request.ApiKey.Enabled)
				}
			}
			serialized, err := json.Marshal(request)
			if err != nil {
				t.Fatalf("marshal request: %v", err)
			}
			if strings.Contains(string(serialized), clear) || strings.Contains(string(serialized), "clientSecret") || strings.Contains(string(serialized), "value") {
				t.Fatalf("request unexpectedly contains credential data: %s", serialized)
			}
		})
	}
}

func testDavinciApplicationResourceModel() davinciApplicationResourceModel {
	return davinciApplicationResourceModel{
		Name:   types.StringValue("planned-name"),
		ApiKey: davinciApplicationApiKeyDefault,
		Oauth:  davinciApplicationOauthDefault,
	}
}

func testDavinciApplicationResponse(apiKeyValue, clientSecret *string) *pingone.DaVinciApplicationResponse {
	return &pingone.DaVinciApplicationResponse{
		Id:   "application-id",
		Name: "application-name",
		ApiKey: &pingone.DaVinciApplicationResponseApiKey{
			Enabled: true,
			Value:   apiKeyValue,
		},
		Oauth: &pingone.DaVinciApplicationResponseOAuth{
			ClientSecret: clientSecret,
			GrantTypes:   []pingone.DaVinciApplicationResponseOAuthGrantType{"authorizationCode"},
			SpjwksUrl:    stringPointer("https://example.com/jwks"),
		},
	}
}

func testDavinciApplicationApiKeyObject(value types.String) types.Object {
	return types.ObjectValueMust(testDavinciApplicationApiKeyAttrTypes(), map[string]attr.Value{
		"enabled": types.BoolValue(true),
		"value":   value,
	})
}

func testDavinciApplicationSecretObject(value types.String) types.Object {
	return types.ObjectValueMust(map[string]attr.Type{"client_secret": types.StringType}, map[string]attr.Value{
		"client_secret": value,
	})
}

func testDavinciApplicationOauthObject(clientSecret types.String) types.Object {
	return types.ObjectValueMust(testDavinciApplicationOauthAttrTypes(), map[string]attr.Value{
		"client_secret":                 clientSecret,
		"enforce_signed_request_openid": types.BoolValue(false),
		"grant_types":                   davinciApplicationOauthGrantTypesDefault,
		"logout_uris":                   emptySetDefault,
		"redirect_uris":                 emptySetDefault,
		"scopes":                        davinciApplicationOauthScopesDefault,
		"sp_jwks_openid":                types.StringNull(),
		"sp_jwks_url":                   types.StringValue("https://example.com/planned-jwks"),
	})
}

func testDavinciApplicationApiKeyAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{"enabled": types.BoolType, "value": types.StringType}
}

func testDavinciApplicationOauthAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"client_secret":                 types.StringType,
		"enforce_signed_request_openid": types.BoolType,
		"grant_types":                   types.SetType{ElemType: types.StringType},
		"logout_uris":                   types.SetType{ElemType: types.StringType},
		"redirect_uris":                 types.SetType{ElemType: types.StringType},
		"scopes":                        types.SetType{ElemType: types.StringType},
		"sp_jwks_openid":                types.StringType,
		"sp_jwks_url":                   types.StringType,
	}
}

func assertDavinciApplicationCredential(t *testing.T, object types.Object, attributeName string, expected types.String) {
	t.Helper()
	if object.IsNull() || object.IsUnknown() {
		t.Fatalf("expected known %s parent object, got %#v", attributeName, object)
	}
	actual, ok := object.Attributes()[attributeName].(types.String)
	if !ok {
		t.Fatalf("expected %s to be a string, got %T", attributeName, object.Attributes()[attributeName])
	}
	if !actual.Equal(expected) {
		t.Fatalf("unexpected %s: expected %v, got %v", attributeName, expected, actual)
	}
}

func stringPointer(value string) *string {
	return &value
}

func boolPointer(value bool) *bool {
	return &value
}
