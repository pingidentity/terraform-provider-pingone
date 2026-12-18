// Copyright © 2026 Ping Identity Corporation

package davinci

import (
	"context"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/pingidentity/pingone-go-client/pingone"
	"github.com/pingidentity/terraform-provider-pingone/internal/framework"
)

var (
	davinciApplicationApiKeyDefault = types.ObjectValueMust(map[string]attr.Type{
		"enabled": types.BoolType,
		"value":   types.StringType,
	}, map[string]attr.Value{
		"enabled": types.BoolValue(true),
		"value":   types.StringUnknown(),
	})
	davinciApplicationOauthGrantTypesDefault = types.SetValueMust(types.StringType, []attr.Value{
		types.StringValue("authorizationCode"),
	})
	davinciApplicationOauthScopesDefault = types.SetValueMust(types.StringType, []attr.Value{
		types.StringValue("openid"),
		types.StringValue("profile"),
	})
	emptySetDefault                = types.SetValueMust(types.StringType, nil)
	davinciApplicationOauthDefault = types.ObjectValueMust(map[string]attr.Type{
		"client_secret":                 types.StringType,
		"enforce_signed_request_openid": types.BoolType,
		"grant_types":                   types.SetType{ElemType: types.StringType},
		"logout_uris":                   types.SetType{ElemType: types.StringType},
		"redirect_uris":                 types.SetType{ElemType: types.StringType},
		"scopes":                        types.SetType{ElemType: types.StringType},
		"sp_jwks_openid":                types.StringType,
		"sp_jwks_url":                   types.StringType,
	}, map[string]attr.Value{
		"client_secret":                 types.StringUnknown(),
		"enforce_signed_request_openid": types.BoolValue(false),
		"grant_types":                   davinciApplicationOauthGrantTypesDefault,
		"logout_uris":                   emptySetDefault,
		"redirect_uris":                 emptySetDefault,
		"scopes":                        davinciApplicationOauthScopesDefault,
		"sp_jwks_openid":                types.StringNull(),
		"sp_jwks_url":                   types.StringNull(),
	})
)

func davinciApplicationStringAttribute(object types.Object, attributeName string) types.String {
	if object.IsNull() || object.IsUnknown() {
		return types.StringNull()
	}

	value, ok := object.Attributes()[attributeName].(types.String)
	if !ok {
		return types.StringNull()
	}
	return value
}

func davinciApplicationCredentialObject(parent types.Object, parentPresent bool, attrTypes map[string]attr.Type, attributes map[string]attr.Value, credentialAttribute string, credential types.String) (types.Object, diag.Diagnostics) {
	if !parentPresent {
		if parent.IsNull() || parent.IsUnknown() {
			return types.ObjectNull(attrTypes), nil
		}

		attributes = make(map[string]attr.Value, len(parent.Attributes()))
		for name, value := range parent.Attributes() {
			attributes[name] = value
		}
	}
	attributes[credentialAttribute] = credential
	return types.ObjectValue(attrTypes, attributes)
}

func davinciApplicationCreateCredentialValues(createResponse *pingone.DaVinciApplicationResponse, priorApiKey, priorClientSecret types.String) (types.String, types.String) {
	var apiKeyValue, clientSecret *string
	if createResponse != nil {
		apiKeyValue, _ = createResponse.ApiKey.GetValueOk()
		clientSecret, _ = createResponse.Oauth.GetClientSecretOk()
	}

	return framework.SecretStringPointerToTF(apiKeyValue, priorApiKey),
		framework.SecretStringPointerToTF(clientSecret, priorClientSecret)
}

// Build the PUT client struct to be used after initial creation
func (model *davinciApplicationResourceModel) buildClientStructPutAfterCreate(createResponse *pingone.DaVinciApplicationResponse) (*pingone.DaVinciApplicationReplaceRequest, diag.Diagnostics) {
	result := &pingone.DaVinciApplicationReplaceRequest{}
	var respDiags diag.Diagnostics
	// First copy over values from the create response. Credentials are deliberately excluded.
	if createResponse != nil && createResponse.ApiKey != nil {
		result.ApiKey = &pingone.DaVinciApplicationReplaceRequestApiKey{
			Enabled: &createResponse.ApiKey.Enabled,
		}
	}
	if createResponse != nil && createResponse.Oauth != nil {
		result.Oauth = &pingone.DaVinciApplicationReplaceRequestOAuth{}
		var grantTypes []pingone.DaVinciApplicationReplaceRequestOAuthGrantType
		for _, grantType := range createResponse.Oauth.GrantTypes {
			grantTypes = append(grantTypes, pingone.DaVinciApplicationReplaceRequestOAuthGrantType(grantType))
		}
		var scopes []pingone.DaVinciApplicationReplaceRequestOAuthScope
		for _, scope := range createResponse.Oauth.Scopes {
			scopes = append(scopes, pingone.DaVinciApplicationReplaceRequestOAuthScope(scope))
		}
		result.Oauth.EnforceSignedRequestOpenid = createResponse.Oauth.EnforceSignedRequestOpenid
		result.Oauth.GrantTypes = grantTypes
		result.Oauth.LogoutUris = createResponse.Oauth.LogoutUris
		result.Oauth.RedirectUris = createResponse.Oauth.RedirectUris
		result.Oauth.Scopes = scopes
		result.Oauth.SpJwksOpenid = createResponse.Oauth.SpJwksOpenid
		result.Oauth.SpjwksUrl = createResponse.Oauth.SpjwksUrl
	}

	// Then overwrite with anything specified in the plan model
	result.Name = model.Name.ValueString()
	if !model.ApiKey.IsNull() && !model.ApiKey.IsUnknown() {
		if result.ApiKey == nil {
			result.ApiKey = &pingone.DaVinciApplicationReplaceRequestApiKey{}
		}
		if !model.ApiKey.Attributes()["enabled"].IsNull() && !model.ApiKey.Attributes()["enabled"].IsUnknown() {
			result.ApiKey.Enabled = model.ApiKey.Attributes()["enabled"].(types.Bool).ValueBoolPointer()
		}
	}
	if !model.Oauth.IsNull() && !model.Oauth.IsUnknown() {
		if result.Oauth == nil {
			result.Oauth = &pingone.DaVinciApplicationReplaceRequestOAuth{}
		}
		oauthAttrs := model.Oauth.Attributes()
		if !oauthAttrs["enforce_signed_request_openid"].IsNull() && !oauthAttrs["enforce_signed_request_openid"].IsUnknown() {
			result.Oauth.EnforceSignedRequestOpenid = oauthAttrs["enforce_signed_request_openid"].(types.Bool).ValueBoolPointer()
		}
		if !oauthAttrs["grant_types"].IsNull() && !oauthAttrs["grant_types"].IsUnknown() {
			result.Oauth.GrantTypes = []pingone.DaVinciApplicationReplaceRequestOAuthGrantType{}
			for _, grantTypesElement := range oauthAttrs["grant_types"].(types.Set).Elements() {
				var grantTypesValue pingone.DaVinciApplicationReplaceRequestOAuthGrantType
				grantTypesEnumValue, err := pingone.NewDaVinciApplicationReplaceRequestOAuthGrantTypeFromValue(grantTypesElement.(types.String).ValueString())
				if err != nil {
					respDiags.AddAttributeError(
						path.Root("grant_types"),
						"Provided value is not valid",
						fmt.Sprintf("The value provided for grant_types is not valid: %s", err.Error()),
					)
				} else {
					grantTypesValue = *grantTypesEnumValue
				}
				result.Oauth.GrantTypes = append(result.Oauth.GrantTypes, grantTypesValue)
			}
		}
		if !oauthAttrs["logout_uris"].IsNull() && !oauthAttrs["logout_uris"].IsUnknown() {
			result.Oauth.LogoutUris = []string{}
			for _, logoutUrisElement := range oauthAttrs["logout_uris"].(types.Set).Elements() {
				result.Oauth.LogoutUris = append(result.Oauth.LogoutUris, logoutUrisElement.(types.String).ValueString())
			}
		}
		if !oauthAttrs["redirect_uris"].IsNull() && !oauthAttrs["redirect_uris"].IsUnknown() {
			result.Oauth.RedirectUris = []string{}
			for _, redirectUrisElement := range oauthAttrs["redirect_uris"].(types.Set).Elements() {
				result.Oauth.RedirectUris = append(result.Oauth.RedirectUris, redirectUrisElement.(types.String).ValueString())
			}
		}
		if !oauthAttrs["scopes"].IsNull() && !oauthAttrs["scopes"].IsUnknown() {
			result.Oauth.Scopes = []pingone.DaVinciApplicationReplaceRequestOAuthScope{}
			for _, scopesElement := range oauthAttrs["scopes"].(types.Set).Elements() {
				var scopesValue pingone.DaVinciApplicationReplaceRequestOAuthScope
				scopesEnumValue, err := pingone.NewDaVinciApplicationReplaceRequestOAuthScopeFromValue(scopesElement.(types.String).ValueString())
				if err != nil {
					respDiags.AddAttributeError(
						path.Root("scopes"),
						"Provided value is not valid",
						fmt.Sprintf("The value provided for scopes is not valid: %s", err.Error()),
					)
				} else {
					scopesValue = *scopesEnumValue
				}
				result.Oauth.Scopes = append(result.Oauth.Scopes, scopesValue)
			}
		}
		if !oauthAttrs["sp_jwks_openid"].IsNull() && !oauthAttrs["sp_jwks_openid"].IsUnknown() {
			result.Oauth.SpJwksOpenid = oauthAttrs["sp_jwks_openid"].(types.String).ValueStringPointer()
		}
		if !oauthAttrs["sp_jwks_url"].IsNull() && !oauthAttrs["sp_jwks_url"].IsUnknown() {
			result.Oauth.SpjwksUrl = oauthAttrs["sp_jwks_url"].(types.String).ValueStringPointer()
		}
	}

	return result, respDiags
}

// Application Creates have to run a POST followed by a PUT to set fields other than name.
func (r *davinciApplicationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data davinciApplicationResourceModel

	if r.Client == nil {
		resp.Diagnostics.AddError(
			"Client not initialized",
			"Expected the PingOne client, got nil.  Please report this issue to the provider maintainers.")
		return
	}

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Create API call logic
	clientData, diags := data.buildClientStructPost()
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	environmentIdUuid, err := uuid.Parse(data.EnvironmentId.ValueString())
	if err != nil {
		resp.Diagnostics.AddAttributeError(
			path.Root("environment_id"),
			"Attribute Validation Error",
			fmt.Sprintf("The value '%s' for attribute '%s' is not a valid UUID: %s", data.EnvironmentId.ValueString(), "EnvironmentId", err.Error()),
		)
		return
	}
	var createResponseData *pingone.DaVinciApplicationResponse
	resp.Diagnostics.Append(framework.ParseResponse(
		ctx,

		func() (any, *http.Response, error) {
			fO, fR, fErr := r.Client.DaVinciApplicationsApi.CreateDavinciApplication(ctx, environmentIdUuid).DaVinciApplicationCreateRequest(*clientData).Execute()
			return framework.CheckEnvironmentExistsOnPermissionsError(ctx, r.Client, data.EnvironmentId.ValueString(), fO, fR, fErr)
		},
		"CreateDavinciApplication",
		framework.DefaultCustomError,
		framework.DefaultCreateReadRetryable,
		&createResponseData,
	)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// In order to update fields, a second call to the PUT endpoint has to be made, because only name can be set on creation.
	// Update API call logic
	updateClientData, diags := data.buildClientStructPutAfterCreate(createResponseData)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var responseData *pingone.DaVinciApplicationResponse
	resp.Diagnostics.Append(framework.ParseResponse(
		ctx,

		func() (any, *http.Response, error) {
			fO, fR, fErr := r.Client.DaVinciApplicationsApi.ReplaceDavinciApplicationById(ctx, environmentIdUuid, createResponseData.Id).DaVinciApplicationReplaceRequest(*updateClientData).Execute()
			return framework.CheckEnvironmentExistsOnPermissionsError(ctx, r.Client, data.EnvironmentId.ValueString(), fO, fR, fErr)
		},
		"ReplaceDavinciApplicationById-Create",
		framework.DefaultCustomError,
		framework.DefaultCreateReadRetryable,
		&responseData,
	)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Prefer credentials disclosed by the initial POST, then usable plan/state credentials, before processing a potentially masked PUT response.
	apiKeyValue, clientSecret := davinciApplicationCreateCredentialValues(
		createResponseData,
		davinciApplicationStringAttribute(data.ApiKey, "value"),
		davinciApplicationStringAttribute(data.Oauth, "client_secret"),
	)
	resp.Diagnostics.Append(data.readClientResponse(responseData, apiKeyValue, clientSecret)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
