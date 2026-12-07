resource "pingone_environment" "my_environment" {
  # ...
}

resource "pingone_logout_settings" "my_logout_settings" {
  environment_id = pingone_environment.my_environment.id

  enable_cross_protocol_slo                  = true
  enable_alt_oidc_post_logout_uri_validation = true

  post_logout_redirect_uris = [
    "https://www.example.com",
    "https://www.example.org",
  ]
}
