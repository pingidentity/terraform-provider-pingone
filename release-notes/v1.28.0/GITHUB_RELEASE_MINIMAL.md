### BREAKING CHANGES

- resource/pingone_davinci_application: Removed computed `api_key.value` and `oauth.client_secret` attributes because the API will no longer return clear credentials. Use `pingone_davinci_application_key` for a managed API key and `pingone_davinci_application_secret` for a managed OAuth client secret instead. Review rotation impact before adding these child resources to existing applications; importing them does not recover an unavailable plaintext credential. Parent `api_key.enabled`, `api_key.value_hash`, and `oauth.client_secret_hash` remain available.

### ENHANCEMENTS

- resource/pingone_davinci_application: Added computed `api_key.value_hash` and `oauth.client_secret_hash` attributes.
- resource/pingone_davinci_application_secret: Added computed `oauth.client_secret_hash`. Handle omitted or asterisk-obfuscated clear values, preserving usable known clear values during refresh and returning null when a new rotated secret is withheld. Require replacement and rotation when the API reports a different current credential fingerprint.
- resource/pingone_davinci_application_key: Added computed `api_key.value_hash`. Handle omitted or asterisk-obfuscated clear values, preserving usable known clear values during refresh and returning null when a new rotated key is withheld. Require replacement and rotation when the API reports a different current credential fingerprint.
- data-source/pingone_davinci_application: Added computed `api_key.value_hash` and `oauth.client_secret_hash` attributes. Return null clear values when clear credentials are omitted or asterisk-obfuscated.
- data-source/pingone_davinci_applications: Added computed `api_key.value_hash` and `oauth.client_secret_hash` attributes for each application. Return null clear values when clear credentials are omitted or asterisk-obfuscated.
- resource/pingone_application_secret: Added computed `secret_hash` and `previous.secret_hash` attributes for V2 secret responses. Preserve cleartext returned by initial rotation and usable prior values during later omitted or asterisk-obfuscated responses. Require replacement and regeneration when the API reports a different current credential fingerprint.
- data-source/pingone_application_secret: Added computed `secret_hash` and `previous.secret_hash` attributes for V2 secret responses. Return null current and previous clear secrets when values are omitted or asterisk-obfuscated.
- resource/pingone_resource_secret: Added computed `secret_hash` and `previous.secret_hash` attributes for V2 secret responses. Preserve cleartext returned by initial rotation and usable prior values during later omitted or asterisk-obfuscated responses. Require replacement and regeneration when the API reports a different current credential fingerprint.
- data-source/pingone_resource_secret: Added computed `secret_hash` and `previous.secret_hash` attributes for V2 secret responses. Return null current and previous clear secrets when values are omitted or asterisk-obfuscated.
- resource/pingone_identity_provider: Added computed `client_secret_hash`, `app_secret_hash`, and `client_secret_signing_key_hash` for applicable identity provider blocks. Preserve configured secrets when API responses omit or obfuscate clear values, and compare later API fingerprints against the managed baseline to detect drift.
- resource/pingone_identity_provider: Added support for `openid_connect.external_idp_account_linking_attribute` and `saml.external_idp_account_linking_attribute`.

### NOTES

- bump `github.com/pingidentity/pingone-go-client` v0.13.2 => v0.14.3
- bump `github.com/pingidentity/pingone-go-sdk-legacy/management` v0.87.1 => v0.88.0

