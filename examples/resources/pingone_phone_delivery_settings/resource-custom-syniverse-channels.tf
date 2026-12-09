resource "pingone_phone_delivery_settings" "my_awesome_custom_syniverse_channels_provider" {
  environment_id = pingone_environment.my_environment.id

  provider_custom_syniverse_channels = {
    name                  = "Syniverse Channels notification sender"
    auth_token            = var.syniverse_auth_token
    selected_channel_name = "SMS Channel"
  }
}
