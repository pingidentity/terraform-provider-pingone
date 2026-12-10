resource "pingone_phone_delivery_settings" "my_awesome_custom_twilio_verify_provider" {
  environment_id = pingone_environment.my_environment.id

  provider_custom_twilio_verify = {
    auth_token        = var.twilio_auth_token
    sid               = var.twilio_sid
    verify_service_id = var.twilio_verify_service_id
  }
}
