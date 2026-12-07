// Copyright © 2026 Ping Identity Corporation

// This file relates to a beta feature described in CDI-1533 (external IdP account linking attribute)

//go:build !beta

package beta

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/pingidentity/pingone-go-sdk-legacy/management"
)

var ExternalIdpAccountLinkingAttributeTFObjectTypes = map[string]attr.Type{}

// The attribute does not exist in GA builds, so the model struct is empty
// (matching the empty TF object type map above).
type ExternalIdpAccountLinkingAttributeResourceModel struct{}

func OIDCResourceSchemaItems() map[string]schema.Attribute {
	return map[string]schema.Attribute{}
}

func SAMLResourceSchemaItems() map[string]schema.Attribute {
	return map[string]schema.Attribute{}
}

// no-op
func AddOIDCBeta(data *management.IdentityProviderOIDC, plan ExternalIdpAccountLinkingAttributeResourceModel) {
}

// no-op
func AddSAMLBeta(data *management.IdentityProviderSAML, plan ExternalIdpAccountLinkingAttributeResourceModel) {
}

func OIDCBetaToTF(apiObject *management.IdentityProviderOIDC) map[string]attr.Value {
	return map[string]attr.Value{}
}

func SAMLBetaToTF(apiObject *management.IdentityProviderSAML) map[string]attr.Value {
	return map[string]attr.Value{}
}
