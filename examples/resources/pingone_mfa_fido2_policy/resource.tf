resource "pingone_environment" "my_environment" {
  # ...
}

resource "pingone_mfa_fido2_policy" "my_awesome_fido2_policy" {
  environment_id = pingone_environment.my_environment.id
  name           = "My awesome FIDO2 policy"

  aggregate_devices        = true
  attestation_requirements = "DIRECT"
  authenticator_attachment = "BOTH"
  credential_mediation     = "OPTIONAL"

  backup_eligibility = {
    allow                         = true
    enforce_during_authentication = false
  }

  device_display_name = "Test Device Max"

  discoverable_credentials = "PREFERRED"

  mds_authenticators_requirements = {
    allowed_authenticator_ids = [
      "authenticator_id_1",
      "authenticator_id_3",
      "authenticator_id_2",
    ]

    enforce_during_authentication = true
    option                        = "SPECIFIC"
  }

  public_key_credential_hints = [
    "SECURITY_KEY",
    "CLIENT_DEVICE",
    "HYBRID",
  ]

  relying_party_id = "pingidentity.com"

  user_display_name_attributes = {
    attributes = [
      {
        name = "email"
      },
      {
        name = "name",
        sub_attributes = [
          {
            name = "given"
          },
          {
            name = "family"
          }
        ]
      },
      {
        name = "username"
      }
    ]
    suffix = "ORG_NAME_AND_ENV_NAME"
  }

  user_verification = {
    enforce_during_authentication = true
    option                        = "REQUIRED"

    pin_requirement = {
      option     = "OPTIONAL"
      min_length = 6
    }
  }
}
