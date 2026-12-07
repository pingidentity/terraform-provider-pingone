resource "pingone_davinci_connector_instance" "sdkIntegratorConnector" {
  environment_id = var.pingone_environment_id

  connector = {
    id = "sdkIntegratorConnector"
  }
  name = "My awesome sdkIntegratorConnector"
  property {
    name  = "customMetadataJson"
    type  = "string"
    value = var.sdkintegratorconnector_property_custom_metadata_json
  }
}
