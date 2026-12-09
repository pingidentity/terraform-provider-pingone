---
page_title: "pingone_phone_delivery_settings Resource - terraform-provider-pingone"
subcategory: "Platform"
description: |-
  Resource to create and manage SMS/voice delivery settings in a PingOne environment.
---

# pingone_phone_delivery_settings (Resource)

Resource to create and manage SMS/voice delivery settings in a PingOne environment.

## Example Usage - Custom Twilio

```terraform
resource "pingone_phone_delivery_settings" "my_awesome_custom_twilio_provider" {
  environment_id = pingone_environment.my_environment.id

  provider_custom_twilio = {
    auth_token = var.twilio_auth_token
    sid        = var.twilio_sid

    selected_numbers = [
      {
        number = var.my_twilio_number
        type   = "PHONE_NUMBER"
      }
    ]
  }
}
```

## Example Usage - Custom Twilio Verify

```terraform
resource "pingone_phone_delivery_settings" "my_awesome_custom_twilio_verify_provider" {
  environment_id = pingone_environment.my_environment.id

  provider_custom_twilio_verify = {
    auth_token        = var.twilio_auth_token
    sid               = var.twilio_sid
    verify_service_id = var.twilio_verify_service_id
  }
}
```

## Example Usage - Custom Twilio Messaging Service

```terraform
resource "pingone_phone_delivery_settings" "my_awesome_custom_twilio_messaging_service_provider" {
  environment_id = pingone_environment.my_environment.id

  provider_custom_twilio_messaging_service = {
    name       = var.twilio_messaging_service_name
    sid        = var.twilio_sid
    auth_token = var.twilio_auth_token

    selected_messaging_service_id = var.twilio_messaging_service_id
  }
}
```

## Example Usage - Custom Syniverse

```terraform
resource "pingone_phone_delivery_settings" "my_awesome_custom_syniverse_provider" {
  environment_id = pingone_environment.my_environment.id

  provider_custom_syniverse = {
    auth_token = var.syniverse_auth_token

    selected_numbers = [
      {
        number = var.my_syniverse_number
        type   = "PHONE_NUMBER"
      }
    ]
  }
}
```

## Example Usage - Custom Syniverse Channels

```terraform
resource "pingone_phone_delivery_settings" "my_awesome_custom_syniverse_channels_provider" {
  environment_id = pingone_environment.my_environment.id

  provider_custom_syniverse_channels = {
    name                  = "Syniverse Channels notification sender"
    auth_token            = var.syniverse_auth_token
    selected_channel_name = "SMS Channel"
  }
}
```

## Example Usage - Custom Provider

```terraform
resource "pingone_phone_delivery_settings" "my_awesome_custom_provider" {
  environment_id = pingone_environment.my_environment.id

  provider_custom = {
    name = "My awesome custom notifications provider"

    authentication = {
      method   = "BASIC"
      username = var.custom_provider_username
      password = var.custom_provider_password
    }

    requests = [
      {
        delivery_method = "SMS"
        method          = "GET"
        url             = "https://api.my-sms-gateway.com/send-sms.json?to=$${to}&from=$${from}&message=$${message}"
      },
      {
        delivery_method = "Voice"
        method          = "POST"
        url             = "https://api.my-voice-gateway.com/send-voice"

        headers = {
          "Content-Type" = "application/json"
        }

        body = jsonencode({
          to      = "$${to}"
          from    = "$${from}"
          message = "$${message}"
        })

        after_tag  = "</Say> <Pause length=\"1\"/>"
        before_tag = "<Say>"
      }
    ]
  }
}
```

## Example Usage - Custom Provider with OAUTH2 Authentication

```terraform
resource "pingone_phone_delivery_settings" "my_awesome_custom_provider_oauth2" {
  environment_id = pingone_environment.my_environment.id

  provider_custom = {
    name = "My awesome custom notifications provider"

    authentication = {
      method        = "OAUTH2"
      auth_url      = "https://auth.my-sms-gateway.com/oauth2/token"
      grant_type    = "CLIENT_CREDENTIALS"
      client_id     = var.custom_provider_client_id
      client_secret = var.custom_provider_client_secret
      scopes        = ["sms:send", "voice:send"]
    }

    requests = [
      {
        delivery_method = "SMS"
        method          = "POST"
        url             = "https://api.my-sms-gateway.com/send-sms"

        headers = {
          "Content-Type" = "application/json"
        }

        body = jsonencode({
          to      = "$${to}"
          from    = "$${from}"
          message = "$${message}"
        })
      }
    ]
  }
}
```

## Example Usage - Custom Provider with Custom Header

```terraform
resource "pingone_phone_delivery_settings" "my_awesome_custom_provider_custom_header" {
  environment_id = pingone_environment.my_environment.id

  provider_custom = {
    name = "My awesome custom notifications provider"

    authentication = {
      method       = "CUSTOM_HEADER"
      header_name  = "X-Api-Key"
      header_value = var.custom_provider_api_key
    }

    requests = [
      {
        delivery_method = "SMS"
        method          = "GET"
        url             = "https://api.my-sms-gateway.com/send-sms.json?to=$${to}&from=$${from}&message=$${message}"
      }
    ]
  }
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `environment_id` (String) The ID of the environment to configure SMS/voice settings for.  Must be a valid PingOne resource ID.  This field is immutable and will trigger a replace plan if changed.

### Optional

- `provider_custom` (Attributes) A single nested attribute with attributes that describe custom phone delivery settings.  Exactly one of the following must be defined: `provider_custom`, `provider_custom_syniverse`, `provider_custom_twilio`, `provider_custom_twilio_messaging_service`, `provider_custom_syniverse_channels`, `provider_custom_twilio_verify`.  If this object is added or removed, a replacement plan is triggered.  Parameters within the object are subject to their own immutability rules. (see [below for nested schema](#nestedatt--provider_custom))
- `provider_custom_syniverse` (Attributes) A single nested attribute with attributes that describe phone delivery settings for a custom syniverse account.  Exactly one of the following must be defined: `provider_custom`, `provider_custom_syniverse`, `provider_custom_twilio`, `provider_custom_twilio_messaging_service`, `provider_custom_syniverse_channels`, `provider_custom_twilio_verify`.  If this object is added or removed, a replacement plan is triggered.  Parameters within the object are subject to their own immutability rules. (see [below for nested schema](#nestedatt--provider_custom_syniverse))
- `provider_custom_syniverse_channels` (Attributes) A single nested attribute with attributes that describe phone delivery settings for a custom Syniverse account using Syniverse Channels.  Exactly one of the following must be defined: `provider_custom`, `provider_custom_twilio`, `provider_custom_syniverse`, `provider_custom_twilio_messaging_service`, `provider_custom_syniverse_channels`, `provider_custom_twilio_verify`.  If this object is added or removed, a replacement plan is triggered.  Parameters within the object are subject to their own immutability rules. (see [below for nested schema](#nestedatt--provider_custom_syniverse_channels))
- `provider_custom_twilio` (Attributes) A single nested attribute with attributes that describe phone delivery settings for a custom Twilio account.  Exactly one of the following must be defined: `provider_custom`, `provider_custom_syniverse`, `provider_custom_twilio`, `provider_custom_twilio_messaging_service`, `provider_custom_syniverse_channels`, `provider_custom_twilio_verify`.  If this object is added or removed, a replacement plan is triggered.  Parameters within the object are subject to their own immutability rules. (see [below for nested schema](#nestedatt--provider_custom_twilio))
- `provider_custom_twilio_messaging_service` (Attributes) A single nested attribute with attributes that describe phone delivery settings for a custom Twilio account, using a Twilio Messaging Service.  Exactly one of the following must be defined: `provider_custom`, `provider_custom_syniverse`, `provider_custom_twilio`, `provider_custom_twilio_messaging_service`, `provider_custom_syniverse_channels`, `provider_custom_twilio_verify`.  If this object is added or removed, a replacement plan is triggered.  Parameters within the object are subject to their own immutability rules. (see [below for nested schema](#nestedatt--provider_custom_twilio_messaging_service))
- `provider_custom_twilio_verify` (Attributes) A single nested attribute with attributes that describe phone delivery settings for a custom Twilio account using the Twilio Verify service.  Exactly one of the following must be defined: `provider_custom`, `provider_custom_syniverse`, `provider_custom_twilio`, `provider_custom_twilio_messaging_service`, `provider_custom_syniverse_channels`, `provider_custom_twilio_verify`.  If this object is added or removed, a replacement plan is triggered.  Parameters within the object are subject to their own immutability rules. (see [below for nested schema](#nestedatt--provider_custom_twilio_verify))

### Read-Only

- `created_at` (String) A string that specifies the time the resource was created.
- `id` (String) The ID of this resource.
- `provider_type` (String) A string that specifies the type of the phone delivery service.  Options are `CUSTOM_PROVIDER`, `CUSTOM_SYNIVERSE`, `CUSTOM_SYNIVERSE_CHANNELS`, `CUSTOM_TWILIO`, `CUSTOM_TWILIO_MESSAGING_SERVICE`, `CUSTOM_TWILIO_VERIFY`.
- `updated_at` (String) A string that specifies the time the resource was last updated.

<a id="nestedatt--provider_custom"></a>
### Nested Schema for `provider_custom`

Required:

- `authentication` (Attributes) A single object that provides authentication settings for authenticating to the custom service API. (see [below for nested schema](#nestedatt--provider_custom--authentication))
- `name` (String) The string that specifies the name of the custom provider used to identify in the PingOne platform.
- `requests` (Attributes Set) One or more objects that describe the outbound custom notification requests. (see [below for nested schema](#nestedatt--provider_custom--requests))

Optional:

- `numbers` (Attributes Set) One or more objects that describe the numbers to use for phone delivery. (see [below for nested schema](#nestedatt--provider_custom--numbers))

<a id="nestedatt--provider_custom--authentication"></a>
### Nested Schema for `provider_custom.authentication`

Required:

- `method` (String) The custom provider account's authentication method.  Options are `BASIC` (`username` and `password` parameters are required to be set), `BEARER` (`token` parameter is required to be set), `CUSTOM_HEADER` (`header_name` and `header_value` parameters are required to be set), `OAUTH2` (`auth_url` parameter is required to be set.  `grant_type` defaults to `CLIENT_CREDENTIALS`, where `client_id` and `client_secret` parameters are required to be set, or `JWT_BEARER`, where `assertion` parameter is required to be set).

Optional:

- `assertion` (String, Sensitive) A string that specifies the JWT assertion used to request the access token from the authorization server.  Must be a valid JWT. Required when `grant_type` is `JWT_BEARER`
- `auth_token` (String, Sensitive) A string that specifies the authentication token to use for the custom provider account. Required when `method` is `BEARER`
- `auth_url` (String) A string that specifies the URL of the authorization server that issues the access token for the custom provider account. Required when `method` is `OAUTH2`
- `client_id` (String) A string that specifies the client ID used to request the access token from the authorization server. Required when `grant_type` is `CLIENT_CREDENTIALS`
- `client_secret` (String, Sensitive) A string that specifies the client secret used to request the access token from the authorization server. Required when `grant_type` is `CLIENT_CREDENTIALS`
- `grant_type` (String) The grant type used to request the access token from the authorization server.  Relevant when `method` is `OAUTH2`.  Options are `CLIENT_CREDENTIALS`, `JWT_BEARER`.  Defaults to `CLIENT_CREDENTIALS`.
- `header_name` (String) A string that specifies the name of the custom header used to authenticate requests to the custom provider. Required when `method` is `CUSTOM_HEADER`
- `header_value` (String, Sensitive) A string that specifies the value of the custom header used to authenticate requests to the custom provider. Required when `method` is `CUSTOM_HEADER`
- `password` (String, Sensitive) A string that specifies the password for the custom provider account. Required when `method` is `BASIC`
- `scopes` (Set of String) A set of strings that specifies the scopes to request in the access token from the authorization server, for example, `sms:send`, `voice:send`.
- `username` (String) A string that specifies the username for the custom provider account. Required when `method` is `BASIC`

Read-Only:

- `client_authentication_method` (String) A string that specifies the method used to send the OAuth 2.0 client credentials to the authorization server.  This is a read-only property computed by the service, relevant when `method` is `OAUTH2`.  Options are `BASIC_AUTH_HEADER`, `BODY`.


<a id="nestedatt--provider_custom--requests"></a>
### Nested Schema for `provider_custom.requests`

Required:

- `delivery_method` (String) A string that specifies the notification's delivery method.  Options are `SMS`, `VOICE`.
- `method` (String) A string that specifies the type of HTTP request method.  Options are `GET`, `POST`.
- `url` (String) The provider's remote gateway or customer gateway URL.  For requests using the `POST` method, use the provider's remote gateway URL.  For requests using the `GET` method, use the provider's remote gateway URL, including the `${to}` and `${message}` mandatory variables, and the optional `${from}` variable, for example: `https://api.transmitsms.com/send-sms.json?to=${to}&from=${from}&message=${message}`

Optional:

- `after_tag` (String) For voice OTP notifications only.  A string that specifies a closing tag which is commonly used by custom providers for defining a pause between each number in the OTP number string.  Example value: `</Say> <Pause length="1"/>`
- `before_tag` (String) For voice OTP notifications only.  A string that specifies an opening tag which is commonly used by custom providers for defining a pause between each number in the OTP number string.  Possible value: `<Say>`.
- `body` (String) Optional when the `method` is `POST`.  A string that specifies the notification's request body. The body should include the `${to}` and `${message}` mandatory variables. For some vendors, the optional `${from}` variable may also be required. For example `messageType=ARN&message=${message}&phoneNumber=${to}&sender=${from}`.  In addition, you can use [dynamic variables](https://apidocs.pingidentity.com/pingone/platform/v1/api/#notifications-templates-dynamic-variables) and the following optional variables:
    - `${voice}` - the type of voice configured for notifications
    - `${locale}` - locale
    - `${otp}` - OTP
    - `${user.username}` - user's username
    - `${user.name.given}` - user's given name
    - `${user.name.family}` - user's family name
- `headers` (Map of String) A map of strings that specifies the notification's request headers, matching the format of the request body. The header should include only one of the following if the `method` is set to `POST`:
    - `content-type` = `application/x-www-form-urlencoded` (where the `body` should be form encoded)
    - `content-type` = `application/json` (where the `body` should be JSON encoded)
- `phone_number_format` (String) A string that specifies the phone number format.  Options are `FULL` (The phone number format with a leading `+` sign, in the E.164 standard format.  For example: `+14155552671`), `NUMBER_ONLY` (The phone number format without a leading `+` sign, in the E.164 standard format.  For example: `14155552671`).  Defaults to `FULL`.


<a id="nestedatt--provider_custom--numbers"></a>
### Nested Schema for `provider_custom.numbers`

Required:

- `capabilities` (Set of String) A collection of the types of phone delivery service capabilities.  Options are `SMS`, `VOICE`.
- `number` (String) A string that specifies the phone number, toll-free number or short code.
- `type` (String) A string that specifies the type of phone number.  Options are `PHONE_NUMBER`, `SHORT_CODE`, `TOLL_FREE`.

Optional:

- `available` (Boolean) A boolean that specifies whether the number is currently available in the provider account.
- `selected` (Boolean) A boolean that specifies whether the number is currently available in the provider account.
- `supported_countries` (Set of String) Specifies the `number`'s supported countries for notification recipients, depending on the phone number type.  If an SMS template has an alphanumeric `sender` ID and also has short code, the `sender` ID will be used for destination countries that support both alphanumeric senders and short codes. For Unites States and Canada that don't support alphanumeric sender IDs, a short code will be used if both an alphanumeric sender and a short code are specified.
    - `SHORT_CODE`: A collection containing a single 2-character ISO country code, for example, `US`, `GB`, `CA`.
    If the custom provider is of `type` `CUSTOM_PROVIDER`, this attribute must not be empty or null.
    For other custom provider types, if this attribute is null (empty is not supported), the specified short code `number` can only be used to dispatch notifications to United States recipient numbers.
    - `TOLL_FREE`: A collection of valid 2-character country ISO codes, for example, `US`, `GB`, `CA`.
    If the custom provider is of `type` `CUSTOM_PROVIDER`, this attribute must not be empty or null.
    For other custom provider types, if this attribute is null (empty is not supported), the specified toll-free `number` can only be used to dispatch notifications to United States recipient numbers.
    - `PHONE_NUMBER`: this attribute cannot be specified.



<a id="nestedatt--provider_custom_syniverse"></a>
### Nested Schema for `provider_custom_syniverse`

Required:

- `auth_token` (String, Sensitive) The secret key of the Syniverse account.  This field is immutable and will trigger a replace plan if changed.
- `selected_numbers` (Attributes Set) One or more objects that describe the numbers to use for phone delivery. (see [below for nested schema](#nestedatt--provider_custom_syniverse--selected_numbers))

Read-Only:

- `service_numbers` (Attributes Set) One or more objects that describe the numbers that are defined in the Twilio service. (see [below for nested schema](#nestedatt--provider_custom_syniverse--service_numbers))

<a id="nestedatt--provider_custom_syniverse--selected_numbers"></a>
### Nested Schema for `provider_custom_syniverse.selected_numbers`

Required:

- `number` (String) A string that specifies the phone number, toll-free number or short code that has been configured in Twilio.

Optional:

- `supported_countries` (Set of String) Specifies the `number`'s supported countries for notification recipients, depending on the phone number type.  If an SMS template has an alphanumeric `sender` ID and also has short code, the `sender` ID will be used for destination countries that support both alphanumeric senders and short codes. For Unites States and Canada that don't support alphanumeric sender IDs, a short code will be used if both an alphanumeric sender and a short code are specified.
    - `SHORT_CODE`: A collection containing a single 2-character ISO country code, for example, `US`, `GB`, `CA`.
    If the custom provider is of `type` `CUSTOM_PROVIDER`, this attribute must not be empty or null.
    For other custom provider types, if this attribute is null (empty is not supported), the specified short code `number` can only be used to dispatch notifications to United States recipient numbers.
    - `TOLL_FREE`: A collection of valid 2-character country ISO codes, for example, `US`, `GB`, `CA`.
    If the custom provider is of `type` `CUSTOM_PROVIDER`, this attribute must not be empty or null.
    For other custom provider types, if this attribute is null (empty is not supported), the specified toll-free `number` can only be used to dispatch notifications to United States recipient numbers.
    - `PHONE_NUMBER`: this attribute cannot be specified.

Read-Only:

- `selected` (Boolean) A boolean that specifies whether the number is currently available in the provider account.
- `type` (String) A string that specifies the type of phone number.  Options are `PHONE_NUMBER`, `SHORT_CODE`, `TOLL_FREE`.


<a id="nestedatt--provider_custom_syniverse--service_numbers"></a>
### Nested Schema for `provider_custom_syniverse.service_numbers`

Read-Only:

- `available` (Boolean) A boolean that specifies whether the number is currently available in the provider account.
- `capabilities` (Set of String) A collection of the types of phone delivery service capabilities.  Options are `SMS`, `VOICE`.
- `number` (String) A string that specifies the phone number, toll-free number or short code.
- `selected` (Boolean) A boolean that specifies whether the number is currently available in the provider account.
- `supported_countries` (Set of String) Specifies the `number`'s supported countries for notification recipients, depending on the phone number type.  If an SMS template has an alphanumeric `sender` ID and also has short code, the `sender` ID will be used for destination countries that support both alphanumeric senders and short codes. For Unites States and Canada that don't support alphanumeric sender IDs, a short code will be used if both an alphanumeric sender and a short code are specified.
    - `SHORT_CODE`: A collection containing a single 2-character ISO country code, for example, `US`, `GB`, `CA`.
    If the custom provider is of `type` `CUSTOM_PROVIDER`, this attribute must not be empty or null.
    For other custom provider types, if this attribute is null (empty is not supported), the specified short code `number` can only be used to dispatch notifications to United States recipient numbers.
    - `TOLL_FREE`: A collection of valid 2-character country ISO codes, for example, `US`, `GB`, `CA`.
    If the custom provider is of `type` `CUSTOM_PROVIDER`, this attribute must not be empty or null.
    For other custom provider types, if this attribute is null (empty is not supported), the specified toll-free `number` can only be used to dispatch notifications to United States recipient numbers.
    - `PHONE_NUMBER`: this attribute cannot be specified.
- `type` (String) A string that specifies the type of phone number.  Options are `PHONE_NUMBER`, `SHORT_CODE`, `TOLL_FREE`.



<a id="nestedatt--provider_custom_syniverse_channels"></a>
### Nested Schema for `provider_custom_syniverse_channels`

Required:

- `auth_token` (String, Sensitive) The secret key of the Syniverse account.  This field is immutable and will trigger a replace plan if changed.
- `name` (String) The name you want to use for the Syniverse Channels provider.
- `selected_channel_name` (String) The name of the channel defined in the Syniverse account to use for sending notifications.  Only one channel per Syniverse Channels sender can be selected.

Read-Only:

- `channels` (Attributes Set) A set of objects that describe the channels defined in the Syniverse account.  Returned when the Syniverse Channels sender is created. (see [below for nested schema](#nestedatt--provider_custom_syniverse_channels--channels))
- `delivery_configurations_exist` (Boolean) A boolean that specifies whether your Syniverse account has a delivery configuration (webhook) defined for your PingOne environment.
- `sms_topic_subscription` (Attributes) A single object that describes the topic subscription for the Syniverse Channels sender. (see [below for nested schema](#nestedatt--provider_custom_syniverse_channels--sms_topic_subscription))
- `voice_topic_subscription` (Attributes) A single object that describes the topic subscription for the Syniverse Channels sender. (see [below for nested schema](#nestedatt--provider_custom_syniverse_channels--voice_topic_subscription))

<a id="nestedatt--provider_custom_syniverse_channels--channels"></a>
### Nested Schema for `provider_custom_syniverse_channels.channels`

Read-Only:

- `available` (Boolean) A boolean that specifies whether the channel is still available in the Syniverse account.
- `capabilities` (Set of String) A collection of the types of phone delivery service capabilities.  Options are `SMS`, `VOICE`.
- `created_at` (String) A string that specifies the time the channel was created.
- `id` (String) The Syniverse ID for the channel.
- `name` (String) The name of the channel.
- `priority` (String) The priority set for the channel in the Syniverse account.
- `selected` (Boolean) A boolean that specifies whether the channel is selected by the admin for sending messages.  Only one channel per Syniverse Channels sender can be selected.


<a id="nestedatt--provider_custom_syniverse_channels--sms_topic_subscription"></a>
### Nested Schema for `provider_custom_syniverse_channels.sms_topic_subscription`

Read-Only:

- `start_date_str` (String) A string that specifies the start date of the subscription.
- `subscribed` (Boolean) A boolean that specifies whether the webhook includes a subscription for the topic.


<a id="nestedatt--provider_custom_syniverse_channels--voice_topic_subscription"></a>
### Nested Schema for `provider_custom_syniverse_channels.voice_topic_subscription`

Read-Only:

- `start_date_str` (String) A string that specifies the start date of the subscription.
- `subscribed` (Boolean) A boolean that specifies whether the webhook includes a subscription for the topic.



<a id="nestedatt--provider_custom_twilio"></a>
### Nested Schema for `provider_custom_twilio`

Required:

- `auth_token` (String, Sensitive) The secret key of the Twilio account.  This field is immutable and will trigger a replace plan if changed.
- `selected_numbers` (Attributes Set) One or more objects that describe the numbers to use for phone delivery. (see [below for nested schema](#nestedatt--provider_custom_twilio--selected_numbers))
- `sid` (String) The public ID of the Twilio account.  This field is immutable and will trigger a replace plan if changed.

Read-Only:

- `service_numbers` (Attributes Set) One or more objects that describe the numbers to use for phone delivery. (see [below for nested schema](#nestedatt--provider_custom_twilio--service_numbers))

<a id="nestedatt--provider_custom_twilio--selected_numbers"></a>
### Nested Schema for `provider_custom_twilio.selected_numbers`

Required:

- `number` (String) A string that specifies the phone number, toll-free number or short code that has been configured in Twilio.
- `type` (String) A string that specifies the type of phone number.  Options are `PHONE_NUMBER`, `SHORT_CODE`, `TOLL_FREE`.

Optional:

- `supported_countries` (Set of String) Specifies the `number`'s supported countries for notification recipients, depending on the phone number type.  If an SMS template has an alphanumeric `sender` ID and also has short code, the `sender` ID will be used for destination countries that support both alphanumeric senders and short codes. For Unites States and Canada that don't support alphanumeric sender IDs, a short code will be used if both an alphanumeric sender and a short code are specified.
    - `SHORT_CODE`: A collection containing a single 2-character ISO country code, for example, `US`, `GB`, `CA`.
    If the custom provider is of `type` `CUSTOM_PROVIDER`, this attribute must not be empty or null.
    For other custom provider types, if this attribute is null (empty is not supported), the specified short code `number` can only be used to dispatch notifications to United States recipient numbers.
    - `TOLL_FREE`: A collection of valid 2-character country ISO codes, for example, `US`, `GB`, `CA`.
    If the custom provider is of `type` `CUSTOM_PROVIDER`, this attribute must not be empty or null.
    For other custom provider types, if this attribute is null (empty is not supported), the specified toll-free `number` can only be used to dispatch notifications to United States recipient numbers.
    - `PHONE_NUMBER`: this attribute cannot be specified.

Read-Only:

- `selected` (Boolean) A boolean that specifies whether the number is currently available in the provider account.


<a id="nestedatt--provider_custom_twilio--service_numbers"></a>
### Nested Schema for `provider_custom_twilio.service_numbers`

Read-Only:

- `available` (Boolean) A boolean that specifies whether the number is currently available in the provider account.
- `capabilities` (Set of String) A collection of the types of phone delivery service capabilities.  Options are `SMS`, `VOICE`.
- `number` (String) A string that specifies the phone number, toll-free number or short code.
- `selected` (Boolean) A boolean that specifies whether the number is currently available in the provider account.
- `supported_countries` (Set of String) Specifies the `number`'s supported countries for notification recipients, depending on the phone number type.  If an SMS template has an alphanumeric `sender` ID and also has short code, the `sender` ID will be used for destination countries that support both alphanumeric senders and short codes. For Unites States and Canada that don't support alphanumeric sender IDs, a short code will be used if both an alphanumeric sender and a short code are specified.
    - `SHORT_CODE`: A collection containing a single 2-character ISO country code, for example, `US`, `GB`, `CA`.
    If the custom provider is of `type` `CUSTOM_PROVIDER`, this attribute must not be empty or null.
    For other custom provider types, if this attribute is null (empty is not supported), the specified short code `number` can only be used to dispatch notifications to United States recipient numbers.
    - `TOLL_FREE`: A collection of valid 2-character country ISO codes, for example, `US`, `GB`, `CA`.
    If the custom provider is of `type` `CUSTOM_PROVIDER`, this attribute must not be empty or null.
    For other custom provider types, if this attribute is null (empty is not supported), the specified toll-free `number` can only be used to dispatch notifications to United States recipient numbers.
    - `PHONE_NUMBER`: this attribute cannot be specified.
- `type` (String) A string that specifies the type of phone number.  Options are `PHONE_NUMBER`, `SHORT_CODE`, `TOLL_FREE`.



<a id="nestedatt--provider_custom_twilio_messaging_service"></a>
### Nested Schema for `provider_custom_twilio_messaging_service`

Required:

- `auth_token` (String, Sensitive) The secret key of the Twilio account.  This field is immutable and will trigger a replace plan if changed.
- `name` (String) The name of the Twilio Messaging Service sender.  This field is immutable and will trigger a replace plan if changed.
- `selected_messaging_service_id` (String) A string that specifies the ID of the messaging service in the Twilio account to use for phone delivery.  Exactly one messaging service must be selected.
- `sid` (String) The public ID of the Twilio account.  This field is immutable and will trigger a replace plan if changed.

Read-Only:

- `messaging_services` (Attributes Set) One or more objects that describe the messaging services that are defined in the Twilio account. (see [below for nested schema](#nestedatt--provider_custom_twilio_messaging_service--messaging_services))

<a id="nestedatt--provider_custom_twilio_messaging_service--messaging_services"></a>
### Nested Schema for `provider_custom_twilio_messaging_service.messaging_services`

Read-Only:

- `messaging_service_id` (String) A string that specifies the ID of the messaging service in the Twilio account.
- `name` (String) A string that specifies the name of the messaging service in the Twilio account.
- `selected` (Boolean) A boolean that specifies whether the messaging service is selected for phone delivery.



<a id="nestedatt--provider_custom_twilio_verify"></a>
### Nested Schema for `provider_custom_twilio_verify`

Required:

- `auth_token` (String, Sensitive) The secret key of the Twilio account.  This field is immutable and will trigger a replace plan if changed.
- `sid` (String) The public ID of the Twilio account.  This field is immutable and will trigger a replace plan if changed.
- `verify_service_id` (String) The Twilio Verify service ID.

## Import

Import is supported using the following syntax, where attributes in `<>` brackets are replaced with the relevant ID.  For example, `<environment_id>` should be replaced with the ID of the environment to import from.

```shell
terraform import pingone_phone_delivery_settings.example <environment_id>/<phone_delivery_settings_id>
```
