### NEW RESOURCES

- pingone_logout_settings

### ENHANCEMENTS

- resource/pingone_phone_delivery_settings: Added a `provider_custom_twilio_verify` configuration block to support Twilio Verify phone delivery providers, including a required `verify_service_id` attribute.
- `data-source/pingone_phone_delivery_settings`: Added a `provider_custom_twilio_verify` block with `sid`, `auth_token`, and `verify_service_id` attributes.
- resource/pingone_phone_delivery_settings: Added a `provider_custom_syniverse_channels` configuration block to support Syniverse Channels phone delivery providers, including channel selection via `selected_channel_name`.
- `data-source/pingone_phone_delivery_settings`: Added a `provider_custom_syniverse_channels` block exposing Syniverse Channels sender and channel information.
- `data-source/pingone_phone_delivery_settings_list`: Added Syniverse Channels sender IDs to the returned IDs.
- `resource/pingone_phone_delivery_settings`: Added a `provider_custom_twilio_messaging_service` configuration block to support Twilio Messaging Service phone delivery providers, including channel selection via `selected_messaging_service_id`.
- `data-source/pingone_phone_delivery_settings`: Added a `provider_custom_twilio_messaging_service` block exposing Twilio Messaging Service sender and service information.
- `data-source/pingone_phone_delivery_settings_list`: Added Twilio Messaging Service sender IDs to the returned IDs.
- `resource/pingone_mfa_fido2_policy`: Added support for the `aggregate_devices`, `credential_mediation`, `ea_unique_identifier_attribute`, `user_display_name_attributes.suffix`, and `user_verification.pin_requirement` fields, and added support for `ENTERPRISE` attestation in `attestation_requirements`.

### BUG FIXES

- `resource/pingone_notification_template_content`: Revert the notification template content changes introduced in v1.25.0 by #1420 and restore the pre-v1.25.0 behavior for importing and reading predefined default content. Updates and deletes of predefined content continue to return PingOne's read-only API errors; this does not make predefined content editable or remotely deletable.

### NOTES

- bump `github.com/pingidentity/pingone-go-sdk-legacy/management` v0.86.0 => v0.87.0
- bump `github.com/pingidentity/pingone-go-client` v0.13.0 => v0.13.2
