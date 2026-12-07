resource "pingone_davinci_connector_instance" "pingOneRecognizeConnector" {
  environment_id = var.pingone_environment_id

  connector = {
    id = "pingOneRecognizeConnector"
  }
  name = "My awesome pingOneRecognizeConnector"
  property {
    name  = "apiKey"
    type  = "string"
    value = var.pingonerecognizeconnector_property_api_key
  }
  property {
    name  = "authenticationCustomTheme"
    type  = "string"
    value = var.pingonerecognizeconnector_property_authentication_custom_theme
  }
  property {
    name  = "button"
    type  = "string"
    value = var.pingonerecognizeconnector_property_button
  }
  property {
    name  = "customerName"
    type  = "string"
    value = var.pingonerecognizeconnector_property_customer_name
  }
  property {
    name  = "enableMobileSdk"
    type  = "string"
    value = var.pingonerecognizeconnector_property_enable_mobile_sdk
  }
  property {
    name  = "enrollmentCustomTheme"
    type  = "string"
    value = var.pingonerecognizeconnector_property_enrollment_custom_theme
  }
  property {
    name  = "htmlConfigAuthenticationForm"
    type  = "string"
    value = var.pingonerecognizeconnector_property_html_config_authentication_form
  }
  property {
    name  = "htmlConfigEnrollmentForm"
    type  = "string"
    value = var.pingonerecognizeconnector_property_html_config_enrollment_form
  }
  property {
    name  = "image"
    type  = "string"
    value = var.pingonerecognizeconnector_property_image
  }
  property {
    name  = "livenessConfiguration"
    type  = "string"
    value = var.pingonerecognizeconnector_property_liveness_configuration
  }
  property {
    name  = "livenessEnvironmentAware"
    type  = "string"
    value = var.pingonerecognizeconnector_property_liveness_environment_aware
  }
  property {
    name  = "mobileApiKey"
    type  = "string"
    value = var.pingonerecognizeconnector_property_mobile_api_key
  }
  property {
    name  = "mobileSDKOptions"
    type  = "string"
    value = var.pingonerecognizeconnector_property_mobile_sdkoptions
  }
  property {
    name  = "pingOneTheme"
    type  = "string"
    value = var.pingonerecognizeconnector_property_ping_one_theme
  }
  property {
    name  = "pingOneThemeId"
    type  = "string"
    value = var.pingonerecognizeconnector_property_ping_one_theme_id
  }
  property {
    name  = "region"
    type  = "string"
    value = var.pingonerecognizeconnector_property_region
  }
  property {
    name  = "scenario"
    type  = "string"
    value = var.pingonerecognizeconnector_property_scenario
  }
  property {
    name  = "sectionLabelMobileNativeSettings"
    type  = "string"
    value = var.pingonerecognizeconnector_property_section_label_mobile_native_settings
  }
  property {
    name  = "useCustomBranding"
    type  = "string"
    value = var.pingonerecognizeconnector_property_use_custom_branding
  }
}
