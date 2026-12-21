// Copyright © 2026 Ping Identity Corporation
package sso

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/pingidentity/pingone-go-sdk-legacy/management"
	"github.com/pingidentity/terraform-provider-pingone/internal/framework"
)

func identityProviderCredentialHashSchemaAttribute(secretDescription string) schema.StringAttribute {
	return schema.StringAttribute{
		Description: framework.SchemaAttributeDescriptionFromMarkdown(fmt.Sprintf("The SHA-256 fingerprint of %s, in `sha256:<hash>` format. A mismatch with the last provider-managed fingerprint schedules an update to restore the configured secret, which can overwrite an externally changed secret. The first observed fingerprint without a prior baseline also schedules one initial in-place update, including after import.", secretDescription)).Description,
		Computed:    true,
	}
}

type identityProviderCredential struct {
	blockName       string
	secretAttribute string
	hashAttribute   string
}

func identityProviderCredentialForType(idpType management.EnumIdentityProviderExt) (identityProviderCredential, bool) {
	switch idpType {
	case management.ENUMIDENTITYPROVIDEREXT_FACEBOOK:
		return identityProviderCredential{blockName: "facebook", secretAttribute: "app_secret", hashAttribute: "app_secret_hash"}, true
	case management.ENUMIDENTITYPROVIDEREXT_GOOGLE:
		return identityProviderCredential{blockName: "google", secretAttribute: "client_secret", hashAttribute: "client_secret_hash"}, true
	case management.ENUMIDENTITYPROVIDEREXT_LINKEDIN:
		return identityProviderCredential{blockName: "linkedin", secretAttribute: "client_secret", hashAttribute: "client_secret_hash"}, true
	case management.ENUMIDENTITYPROVIDEREXT_LINKEDIN_OIDC:
		return identityProviderCredential{blockName: "linkedin_oidc", secretAttribute: "client_secret", hashAttribute: "client_secret_hash"}, true
	case management.ENUMIDENTITYPROVIDEREXT_YAHOO:
		return identityProviderCredential{blockName: "yahoo", secretAttribute: "client_secret", hashAttribute: "client_secret_hash"}, true
	case management.ENUMIDENTITYPROVIDEREXT_AMAZON:
		return identityProviderCredential{blockName: "amazon", secretAttribute: "client_secret", hashAttribute: "client_secret_hash"}, true
	case management.ENUMIDENTITYPROVIDEREXT_TWITTER:
		return identityProviderCredential{blockName: "twitter", secretAttribute: "client_secret", hashAttribute: "client_secret_hash"}, true
	case management.ENUMIDENTITYPROVIDEREXT_APPLE:
		return identityProviderCredential{blockName: "apple", secretAttribute: "client_secret_signing_key", hashAttribute: "client_secret_signing_key_hash"}, true
	case management.ENUMIDENTITYPROVIDEREXT_PAYPAL:
		return identityProviderCredential{blockName: "paypal", secretAttribute: "client_secret", hashAttribute: "client_secret_hash"}, true
	case management.ENUMIDENTITYPROVIDEREXT_MICROSOFT:
		return identityProviderCredential{blockName: "microsoft", secretAttribute: "client_secret", hashAttribute: "client_secret_hash"}, true
	case management.ENUMIDENTITYPROVIDEREXT_GITHUB:
		return identityProviderCredential{blockName: "github", secretAttribute: "client_secret", hashAttribute: "client_secret_hash"}, true
	case management.ENUMIDENTITYPROVIDEREXT_OPENID_CONNECT:
		return identityProviderCredential{blockName: "openid_connect", secretAttribute: "client_secret", hashAttribute: "client_secret_hash"}, true
	default:
		return identityProviderCredential{}, false
	}
}

func identityProviderCredentialForModel(data *identityProviderResourceModelV1) (identityProviderCredential, bool) {
	if data == nil {
		return identityProviderCredential{}, false
	}
	for _, idpType := range []management.EnumIdentityProviderExt{
		management.ENUMIDENTITYPROVIDEREXT_FACEBOOK,
		management.ENUMIDENTITYPROVIDEREXT_GOOGLE,
		management.ENUMIDENTITYPROVIDEREXT_LINKEDIN,
		management.ENUMIDENTITYPROVIDEREXT_LINKEDIN_OIDC,
		management.ENUMIDENTITYPROVIDEREXT_YAHOO,
		management.ENUMIDENTITYPROVIDEREXT_AMAZON,
		management.ENUMIDENTITYPROVIDEREXT_TWITTER,
		management.ENUMIDENTITYPROVIDEREXT_APPLE,
		management.ENUMIDENTITYPROVIDEREXT_PAYPAL,
		management.ENUMIDENTITYPROVIDEREXT_MICROSOFT,
		management.ENUMIDENTITYPROVIDEREXT_GITHUB,
		management.ENUMIDENTITYPROVIDEREXT_OPENID_CONNECT,
	} {
		credential, ok := identityProviderCredentialForType(idpType)
		if !ok {
			continue
		}
		object := identityProviderCredentialObject(data, credential)
		if !object.IsNull() && !object.IsUnknown() {
			return credential, true
		}
	}
	return identityProviderCredential{}, false
}

func identityProviderCredentialObject(data *identityProviderResourceModelV1, credential identityProviderCredential) types.Object {
	if data == nil {
		return types.ObjectNull(nil)
	}
	switch credential.blockName {
	case "facebook":
		return data.Facebook
	case "google":
		return data.Google
	case "linkedin":
		return data.LinkedIn
	case "linkedin_oidc":
		return data.LinkedInOIDC
	case "yahoo":
		return data.Yahoo
	case "amazon":
		return data.Amazon
	case "twitter":
		return data.Twitter
	case "apple":
		return data.Apple
	case "paypal":
		return data.Paypal
	case "microsoft":
		return data.Microsoft
	case "github":
		return data.Github
	case "openid_connect":
		return data.OpenIDConnect
	default:
		return types.ObjectNull(nil)
	}
}

// identityProviderCredentialForAPI returns a supported credential and whether a fingerprint is available.
func identityProviderCredentialForAPI(apiObject *management.IdentityProvider) (identityProviderCredential, *string, bool) {
	if apiObject == nil {
		return identityProviderCredential{}, nil, false
	}
	if object := apiObject.IdentityProviderFacebook; object != nil {
		credential, ok := identityProviderCredentialForType(object.GetType())
		hash, hashOk := object.GetAppSecretHashOk()
		return credential, hash, ok && hashOk
	}
	if object := apiObject.IdentityProviderClientIDClientSecret; object != nil {
		credential, ok := identityProviderCredentialForType(object.GetType())
		hash, hashOk := object.GetClientSecretHashOk()
		return credential, hash, ok && hashOk
	}
	if object := apiObject.IdentityProviderApple; object != nil {
		credential, ok := identityProviderCredentialForType(object.GetType())
		hash, hashOk := object.GetClientSecretSigningKeyHashOk()
		return credential, hash, ok && hashOk
	}
	if object := apiObject.IdentityProviderPaypal; object != nil {
		credential, ok := identityProviderCredentialForType(object.GetType())
		hash, hashOk := object.GetClientSecretHashOk()
		return credential, hash, ok && hashOk
	}
	if object := apiObject.IdentityProviderMicrosoft; object != nil {
		credential, ok := identityProviderCredentialForType(object.GetType())
		hash, hashOk := object.GetClientSecretHashOk()
		return credential, hash, ok && hashOk
	}
	if object := apiObject.IdentityProviderOIDC; object != nil {
		credential, ok := identityProviderCredentialForType(object.GetType())
		hash, hashOk := object.GetClientSecretHashOk()
		return credential, hash, ok && hashOk
	}
	return identityProviderCredential{}, nil, false
}

func identityProviderCredentialString(object types.Object, attributeName string) types.String {
	if object.IsNull() || object.IsUnknown() {
		return types.StringNull()
	}
	value, ok := object.Attributes()[attributeName].(types.String)
	if !ok {
		return types.StringNull()
	}
	return value
}

func identityProviderSecretToTF(apiSecret *string, priorObject types.Object, secretAttribute string) types.String {
	return framework.SecretStringPointerToTF(apiSecret, identityProviderCredentialString(priorObject, secretAttribute))
}

func identityProviderRecordObservedHash(ctx context.Context, resp *resource.ReadResponse, prior *identityProviderResourceModelV1, apiObject *management.IdentityProvider) {
	credential, observedHash, ok := identityProviderCredentialForAPI(apiObject)
	if !ok {
		return
	}
	priorObject := identityProviderCredentialObject(prior, credential)
	priorHash := identityProviderCredentialString(priorObject, credential.hashAttribute)
	resp.Diagnostics.Append(framework.RecordObservedCredentialHash(ctx, resp.Private, priorHash.ValueString(), observedHash, observedHash != nil)...)
}

func identityProviderRecordManagedHash(ctx context.Context, respPrivate interface {
	GetKey(context.Context, string) ([]byte, diag.Diagnostics)
	SetKey(context.Context, string, []byte) diag.Diagnostics
}, apiObject *management.IdentityProvider) diag.Diagnostics {
	_, hash, ok := identityProviderCredentialForAPI(apiObject)
	if !ok {
		return nil
	}
	return framework.RecordManagedCredentialHash(ctx, respPrivate, hash, hash != nil)
}

func (r *IdentityProviderResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || req.State.Raw.IsNull() {
		return
	}
	rotationRequired, diags := framework.RequiresCredentialRotation(ctx, req.Private)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() || !rotationRequired {
		return
	}
	var plan, state identityProviderResourceModelV1
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	planCredential, planOk := identityProviderCredentialForModel(&plan)
	stateCredential, stateOk := identityProviderCredentialForModel(&state)
	if !planOk || !stateOk || planCredential != stateCredential {
		return
	}
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root(planCredential.blockName).AtName(planCredential.hashAttribute), types.StringUnknown())...)
}
