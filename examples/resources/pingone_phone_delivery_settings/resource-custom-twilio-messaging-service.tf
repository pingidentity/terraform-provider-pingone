resource "pingone_phone_delivery_settings" "my_awesome_custom_twilio_messaging_service_provider" {
  environment_id = pingone_environment.my_environment.id

  provider_custom_twilio_messaging_service = {
    name       = var.twilio_messaging_service_name
    sid        = var.twilio_sid
    auth_token = var.twilio_auth_token

    selected_messaging_services = [
      {
        messaging_service_id = var.twilio_messaging_service_id
      }
    ]
  }
}
