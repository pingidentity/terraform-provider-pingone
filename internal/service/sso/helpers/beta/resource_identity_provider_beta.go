// Copyright © 2026 Ping Identity Corporation

// This file relates to a beta feature described in CDI-1533 (external IdP account linking attribute)

//go:build beta

package beta

import (
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/pingidentity/pingone-go-sdk-legacy/management"
	"github.com/pingidentity/terraform-provider-pingone/internal/framework"
)

// Protocol defaults that the Management API echoes when the override is unset.
//
// These are deliberately NOT settable via a schema Default: in environments
// where the PingOne external IdP account linking feature is disabled the API
// never returns the field, and a static default would be planned and sent to
// the API regardless.
const (
	identityProviderOIDCDefaultExternalIdpAccountLinkingAttribute = "providerAttributes.sub"
	identityProviderSAMLDefaultExternalIdpAccountLinkingAttribute = "samlAssertion.subject"
)

var ExternalIdpAccountLinkingAttributeTFObjectTypes = map[string]attr.Type{
	"external_idp_account_linking_attribute": types.StringType,
}

type ExternalIdpAccountLinkingAttributeResourceModel struct {
	ExternalIdpAccountLinkingAttribute types.String `tfsdk:"external_idp_account_linking_attribute"`
}

func OIDCResourceSchemaItems() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"external_idp_account_linking_attribute": schema.StringAttribute{
			Description: framework.SchemaAttributeDescriptionFromMarkdown("A string that specifies the source attribute from the external identity provider that is used to link accounts with PingOne users.  Custom values must be prefixed with `providerAttributes.` (for example, `providerAttributes.email`).").DefaultValue(identityProviderOIDCDefaultExternalIdpAccountLinkingAttribute).Beta("To use this field, the environment must be enabled with the PingOne feature flag for external identity provider account linking attribute configuration.  Removing this field from the configuration retains the previously configured value; set the field to `providerAttributes.sub` to restore the default value.").Description,
			Optional:    true,
			Computed:    true,

			// The API rejects PUT requests that omit the attribute once it has been
			// set, so the stored value must be carried through on updates (including
			// when the field is removed from the configuration).
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},

			Validators: []validator.String{
				stringvalidator.RegexMatches(
					regexp.MustCompile(`^providerAttributes\..+$`),
					"External identity provider account linking attribute must be prefixed with `providerAttributes.` (for example, `providerAttributes.sub`).",
				),
			},
		},
	}
}

func SAMLResourceSchemaItems() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"external_idp_account_linking_attribute": schema.StringAttribute{
			Description: framework.SchemaAttributeDescriptionFromMarkdown("A string that specifies the source attribute from the external identity provider that is used to link accounts with PingOne users.  Custom values must be prefixed with `providerAttributes.` (for example, `providerAttributes.email`).").DefaultValue(identityProviderSAMLDefaultExternalIdpAccountLinkingAttribute).Beta("To use this field, the environment must be enabled with the PingOne feature flag for external identity provider account linking attribute configuration.  Removing this field from the configuration retains the previously configured value; set the field to `samlAssertion.subject` to restore the default value.").Description,
			Optional:    true,
			Computed:    true,

			// The API rejects PUT requests that omit the attribute once it has been
			// set, so the stored value must be carried through on updates (including
			// when the field is removed from the configuration).
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},

			Validators: []validator.String{
				stringvalidator.RegexMatches(
					regexp.MustCompile(`^(samlAssertion\.subject|providerAttributes\..+)$`),
					"External identity provider account linking attribute must be prefixed with `providerAttributes.` (for example, `providerAttributes.email`), or set to the default `samlAssertion.subject`.",
				),
			},
		},
	}
}

// AddOIDCBeta sets the account linking attribute on the API object.  The value
// is always sent when known, including the protocol default (the API accepts
// explicit default values, and rejects PUT requests that omit the attribute
// once an override has been set).
func AddOIDCBeta(data *management.IdentityProviderOIDC, plan ExternalIdpAccountLinkingAttributeResourceModel) {
	if !plan.ExternalIdpAccountLinkingAttribute.IsNull() && !plan.ExternalIdpAccountLinkingAttribute.IsUnknown() {
		data.SetExternalIdpAccountLinkingAttribute(plan.ExternalIdpAccountLinkingAttribute.ValueString())
	}
}

// AddSAMLBeta sets the account linking attribute on the API object.  The value
// is always sent when known, including the protocol default (the API accepts
// explicit default values, and rejects PUT requests that omit the attribute
// once an override has been set).
func AddSAMLBeta(data *management.IdentityProviderSAML, plan ExternalIdpAccountLinkingAttributeResourceModel) {
	if !plan.ExternalIdpAccountLinkingAttribute.IsNull() && !plan.ExternalIdpAccountLinkingAttribute.IsUnknown() {
		data.SetExternalIdpAccountLinkingAttribute(plan.ExternalIdpAccountLinkingAttribute.ValueString())
	}
}

func OIDCBetaToTF(apiObject *management.IdentityProviderOIDC) map[string]attr.Value {
	return map[string]attr.Value{
		"external_idp_account_linking_attribute": framework.StringOkToTF(apiObject.GetExternalIdpAccountLinkingAttributeOk()),
	}
}

func SAMLBetaToTF(apiObject *management.IdentityProviderSAML) map[string]attr.Value {
	return map[string]attr.Value{
		"external_idp_account_linking_attribute": framework.StringOkToTF(apiObject.GetExternalIdpAccountLinkingAttributeOk()),
	}
}
