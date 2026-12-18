### NEW RESOURCES

[a77acbad](https://github.com/pingidentity/terraform-provider-pingone/commit/a77acbad) pingone_logout_settings [#1453](https://github.com/pingidentity/terraform-provider-pingone/pull/1453)

### ENHANCEMENTS

[3949c6b9](https://github.com/pingidentity/terraform-provider-pingone/commit/3949c6b9) resource/pingone_phone_delivery_settings: Added a `provider_custom_twilio_verify` configuration block to support Twilio Verify phone delivery providers, including a required `verify_service_id` attribute. [#1456](https://github.com/pingidentity/terraform-provider-pingone/pull/1456)
[3949c6b9](https://github.com/pingidentity/terraform-provider-pingone/commit/3949c6b9) `data-source/pingone_phone_delivery_settings`: Added a `provider_custom_twilio_verify` block with `sid`, `auth_token`, and `verify_service_id` attributes. [#1456](https://github.com/pingidentity/terraform-provider-pingone/pull/1456)
[213c112a](https://github.com/pingidentity/terraform-provider-pingone/commit/213c112a) resource/pingone_phone_delivery_settings: Added a `provider_custom_syniverse_channels` configuration block to support Syniverse Channels phone delivery providers, including channel selection via `selected_channel_name`. [#1457](https://github.com/pingidentity/terraform-provider-pingone/pull/1457)
[213c112a](https://github.com/pingidentity/terraform-provider-pingone/commit/213c112a) `data-source/pingone_phone_delivery_settings`: Added a `provider_custom_syniverse_channels` block exposing Syniverse Channels sender and channel information. [#1457](https://github.com/pingidentity/terraform-provider-pingone/pull/1457)
[213c112a](https://github.com/pingidentity/terraform-provider-pingone/commit/213c112a) `data-source/pingone_phone_delivery_settings_list`: Added Syniverse Channels sender IDs to the returned IDs. [#1457](https://github.com/pingidentity/terraform-provider-pingone/pull/1457)
[4349fa2a](https://github.com/pingidentity/terraform-provider-pingone/commit/4349fa2a) `resource/pingone_phone_delivery_settings`: Added a `provider_custom_twilio_messaging_service` configuration block to support Twilio Messaging Service phone delivery providers, including channel selection via `selected_messaging_service_id`. [#1458](https://github.com/pingidentity/terraform-provider-pingone/pull/1458)
[4349fa2a](https://github.com/pingidentity/terraform-provider-pingone/commit/4349fa2a) `data-source/pingone_phone_delivery_settings`: Added a `provider_custom_twilio_messaging_service` block exposing Twilio Messaging Service sender and service information. [#1458](https://github.com/pingidentity/terraform-provider-pingone/pull/1458)
[4349fa2a](https://github.com/pingidentity/terraform-provider-pingone/commit/4349fa2a) `data-source/pingone_phone_delivery_settings_list`: Added Twilio Messaging Service sender IDs to the returned IDs. [#1458](https://github.com/pingidentity/terraform-provider-pingone/pull/1458)
[6eebf6f8](https://github.com/pingidentity/terraform-provider-pingone/commit/6eebf6f8) `resource/pingone_mfa_fido2_policy`: Added support for the `aggregate_devices`, `credential_mediation`, `ea_unique_identifier_attribute`, `user_display_name_attributes.suffix`, and `user_verification.pin_requirement` fields, and added support for `ENTERPRISE` attestation in `attestation_requirements`. [#1459](https://github.com/pingidentity/terraform-provider-pingone/pull/1459)

### BUG FIXES

[24ddeacc](https://github.com/pingidentity/terraform-provider-pingone/commit/24ddeacc) `resource/pingone_notification_template_content`: Revert the notification template content changes introduced in v1.25.0 by #1420 and restore the pre-v1.25.0 behavior for importing and reading predefined default content. Updates and deletes of predefined content continue to return PingOne's read-only API errors; this does not make predefined content editable or remotely deletable. [#1463](https://github.com/pingidentity/terraform-provider-pingone/pull/1463)

### NOTES

[3949c6b9](https://github.com/pingidentity/terraform-provider-pingone/commit/3949c6b9) bump `github.com/pingidentity/pingone-go-sdk-legacy/management` v0.86.0 => v0.87.0 [#1456](https://github.com/pingidentity/terraform-provider-pingone/pull/1456)
[5f7d5a01](https://github.com/pingidentity/terraform-provider-pingone/commit/5f7d5a01) bump `github.com/pingidentity/pingone-go-client` v0.13.0 => v0.13.2 [#1464](https://github.com/pingidentity/terraform-provider-pingone/pull/1464)
