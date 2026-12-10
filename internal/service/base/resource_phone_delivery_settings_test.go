// Copyright © 2026 Ping Identity Corporation

package base_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/pingidentity/terraform-provider-pingone/internal/acctest"
	acctestlegacysdk "github.com/pingidentity/terraform-provider-pingone/internal/acctest/legacysdk"
	"github.com/pingidentity/terraform-provider-pingone/internal/acctest/service/base"
	baselegacysdk "github.com/pingidentity/terraform-provider-pingone/internal/acctest/service/base/legacysdk"
	client "github.com/pingidentity/terraform-provider-pingone/internal/client"
	"github.com/pingidentity/terraform-provider-pingone/internal/verify"
)

func TestAccPhoneDeliverySettings_RemovalDrift(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_phone_delivery_settings.%s", resourceName)

	environmentName := acctest.ResourceNameGenEnvironment()

	name := resourceName

	licenseID := os.Getenv("PINGONE_LICENSE_ID")

	var phoneDeliverySettingsID, environmentID string

	var p1Client *client.Client
	var ctx = context.Background()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNewEnvironment(t)
			acctest.PreCheckNoBeta(t)
			p1Client = acctestlegacysdk.PreCheckTestClient(ctx, t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             base.PhoneDeliverySettings_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// Configure
			{
				Config: testAccPhoneDeliverySettingsConfig_NewEnv(environmentName, licenseID, resourceName, name),
				Check:  base.PhoneDeliverySettings_GetIDs(resourceFullName, &environmentID, &phoneDeliverySettingsID),
			},
			{
				PreConfig: func() {
					base.PhoneDeliverySettings_RemovalDrift_PreConfig(ctx, p1Client.API.ManagementAPIClient, t, environmentID, phoneDeliverySettingsID)
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
			},
			// Test removal of the environment
			{
				Config: testAccPhoneDeliverySettingsConfig_NewEnv(environmentName, licenseID, resourceName, name),
				Check:  base.PhoneDeliverySettings_GetIDs(resourceFullName, &environmentID, &phoneDeliverySettingsID),
			},
			{
				PreConfig: func() {
					baselegacysdk.Environment_RemovalDrift_PreConfig(ctx, p1Client.API.ManagementAPIClient, t, environmentID)
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccPhoneDeliverySettings_NewEnv(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_phone_delivery_settings.%s", resourceName)

	environmentName := acctest.ResourceNameGenEnvironment()

	name := resourceName

	licenseID := os.Getenv("PINGONE_LICENSE_ID")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNewEnvironment(t)
			acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             base.PhoneDeliverySettings_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			{
				Config: testAccPhoneDeliverySettingsConfig_NewEnv(environmentName, licenseID, resourceName, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(resourceFullName, "id", verify.P1ResourceIDRegexpFullString),
				),
			},
		},
	})
}

func TestAccPhoneDeliverySettings_Custom_Twilio(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_phone_delivery_settings.%s", resourceName)

	environmentName := acctest.ResourceNameGenEnvironment()

	licenseID := os.Getenv("PINGONE_LICENSE_ID")

	twilioSID := os.Getenv("PINGONE_TWILIO_SID")
	twilioAuthToken := os.Getenv("PINGONE_TWILIO_AUTH_TOKEN")
	number := os.Getenv("PINGONE_TWILIO_NUMBER")

	check := resource.ComposeTestCheckFunc(
		resource.TestMatchResourceAttr(resourceFullName, "id", verify.P1ResourceIDRegexpFullString),
		resource.TestMatchResourceAttr(resourceFullName, "environment_id", verify.P1ResourceIDRegexpFullString),
		resource.TestCheckResourceAttr(resourceFullName, "provider_type", "CUSTOM_TWILIO"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom"),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom_twilio.sid", twilioSID),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom_twilio.auth_token", twilioAuthToken),
		resource.TestCheckTypeSetElemNestedAttrs(resourceFullName, "provider_custom_twilio.selected_numbers.*", map[string]string{
			"number":   number,
			"selected": "true",
			"type":     "PHONE_NUMBER",
		}),
		resource.TestCheckTypeSetElemNestedAttrs(resourceFullName, "provider_custom_twilio.service_numbers.*", map[string]string{
			"available":      "true",
			"capabilities.#": "2",
			"capabilities.0": "SMS",
			"capabilities.1": "VOICE",
			"number":         number,
			"selected":       "true",
			"type":           "PHONE_NUMBER",
		}),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom_syniverse"),
		resource.TestMatchResourceAttr(resourceFullName, "created_at", verify.RFC3339Regexp),
		resource.TestMatchResourceAttr(resourceFullName, "updated_at", verify.RFC3339Regexp),
	)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNoBeta(t)
			acctest.PreCheckNewEnvironment(t)
			acctest.PreCheckTwilio(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             base.PhoneDeliverySettings_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			{
				Config: testAccPhoneDeliverySettingsConfig_Custom_Twilio(environmentName, licenseID, resourceName, twilioSID, twilioAuthToken, number),
				Check:  check,
			},
			{
				ResourceName: resourceFullName,
				ImportStateIdFunc: func() resource.ImportStateIdFunc {
					return func(s *terraform.State) (string, error) {
						rs, ok := s.RootModule().Resources[resourceFullName]
						if !ok {
							return "", fmt.Errorf("resource not found: %s", resourceFullName)
						}

						return fmt.Sprintf("%s/%s", rs.Primary.Attributes["environment_id"], rs.Primary.ID), nil
					}
				}(),
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"provider_custom_twilio.auth_token",
					"provider_custom_twilio.selected_numbers.#",
					"provider_custom_twilio.selected_numbers.0.%",
					"provider_custom_twilio.selected_numbers.0.number",
					"provider_custom_twilio.selected_numbers.0.selected",
					"provider_custom_twilio.selected_numbers.0.type",
				},
			},
			{
				Config:  testAccPhoneDeliverySettingsConfig_Custom_Twilio(environmentName, licenseID, resourceName, twilioSID, twilioAuthToken, number),
				Destroy: true,
			},
			// Errors
			{
				Config:      testAccPhoneDeliverySettingsConfig_Custom_Twilio(environmentName, licenseID, resourceName, "unknownsid", twilioAuthToken, number),
				ExpectError: regexp.MustCompile(`Authentication error`),
			},
			{
				Config:      testAccPhoneDeliverySettingsConfig_Custom_Twilio(environmentName, licenseID, resourceName, twilioSID, "unknownauthtoken", number),
				ExpectError: regexp.MustCompile(`Authentication error`),
			},
		},
	})
}

func TestAccPhoneDeliverySettings_Custom_Syniverse(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_phone_delivery_settings.%s", resourceName)

	environmentName := acctest.ResourceNameGenEnvironment()

	licenseID := os.Getenv("PINGONE_LICENSE_ID")

	syniverseAuthToken := os.Getenv("PINGONE_SYNIVERSE_AUTH_TOKEN")
	number := os.Getenv("PINGONE_SYNIVERSE_NUMBER")

	check := resource.ComposeTestCheckFunc(
		resource.TestMatchResourceAttr(resourceFullName, "id", verify.P1ResourceIDRegexpFullString),
		resource.TestMatchResourceAttr(resourceFullName, "environment_id", verify.P1ResourceIDRegexpFullString),
		resource.TestCheckResourceAttr(resourceFullName, "provider_type", "CUSTOM_SYNIVERSE"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom_twilio"),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom_syniverse.auth_token", syniverseAuthToken),
		resource.TestCheckTypeSetElemNestedAttrs(resourceFullName, "provider_custom_syniverse.selected_numbers.*", map[string]string{
			"number":   number,
			"selected": "true",
			"type":     "PHONE_NUMBER",
		}),
		resource.TestCheckTypeSetElemNestedAttrs(resourceFullName, "provider_custom_syniverse.service_numbers.*", map[string]string{
			"available":      "true",
			"capabilities.#": "2",
			"capabilities.0": "SMS",
			"capabilities.1": "VOICE",
			"number":         number,
			"selected":       "true",
			"type":           "PHONE_NUMBER",
		}),
		resource.TestMatchResourceAttr(resourceFullName, "created_at", verify.RFC3339Regexp),
		resource.TestMatchResourceAttr(resourceFullName, "updated_at", verify.RFC3339Regexp),
	)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNoBeta(t)
			acctest.PreCheckNewEnvironment(t)
			acctest.PreCheckSyniverse(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             base.PhoneDeliverySettings_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			{
				Config: testAccPhoneDeliverySettingsConfig_Custom_Syniverse(environmentName, licenseID, resourceName, syniverseAuthToken, number),
				Check:  check,
			},
			{
				ResourceName: resourceFullName,
				ImportStateIdFunc: func() resource.ImportStateIdFunc {
					return func(s *terraform.State) (string, error) {
						rs, ok := s.RootModule().Resources[resourceFullName]
						if !ok {
							return "", fmt.Errorf("resource not found: %s", resourceFullName)
						}

						return fmt.Sprintf("%s/%s", rs.Primary.Attributes["environment_id"], rs.Primary.ID), nil
					}
				}(),
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"provider_custom_syniverse.auth_token",
					"provider_custom_syniverse.selected_numbers.#",
					"provider_custom_syniverse.selected_numbers.0.%",
					"provider_custom_syniverse.selected_numbers.0.number",
					"provider_custom_syniverse.selected_numbers.0.selected",
					"provider_custom_syniverse.selected_numbers.0.type",
				},
			},
			{
				Config:  testAccPhoneDeliverySettingsConfig_Custom_Syniverse(environmentName, licenseID, resourceName, syniverseAuthToken, number),
				Destroy: true,
			},
			// Errors
			{
				Config:      testAccPhoneDeliverySettingsConfig_Custom_Syniverse(environmentName, licenseID, resourceName, "unknownauthtoken", number),
				ExpectError: regexp.MustCompile(`Authentication Error`),
			},
		},
	})
}

func TestAccPhoneDeliverySettings_Custom_SyniverseChannels(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_phone_delivery_settings.%s", resourceName)

	environmentName := acctest.ResourceNameGenEnvironment()

	licenseID := os.Getenv("PINGONE_LICENSE_ID")

	syniverseChannelsAuthToken := os.Getenv("PINGONE_SYNIVERSE_CHANNELS_AUTH_TOKEN")
	senderName := resourceName + "-sender"
	selectedChannelName := os.Getenv("PINGONE_SYNIVERSE_CHANNELS_CHANNEL_NAME")
	alternateChannelName := os.Getenv("PINGONE_SYNIVERSE_CHANNELS_ALT_CHANNEL_NAME")
	if alternateChannelName == "" {
		alternateChannelName = "Voice Channel"
	}

	check := resource.ComposeTestCheckFunc(
		resource.TestMatchResourceAttr(resourceFullName, "id", verify.P1ResourceIDRegexpFullString),
		resource.TestMatchResourceAttr(resourceFullName, "environment_id", verify.P1ResourceIDRegexpFullString),
		resource.TestCheckResourceAttr(resourceFullName, "provider_type", "CUSTOM_SYNIVERSE_CHANNELS"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom_twilio"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom_syniverse"),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom_syniverse_channels.name", senderName),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom_syniverse_channels.auth_token", syniverseChannelsAuthToken),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom_syniverse_channels.selected_channel_name", selectedChannelName),
		resource.TestMatchResourceAttr(resourceFullName, "provider_custom_syniverse_channels.channels.#", regexp.MustCompile(`[1-9][0-9]*`)),
		resource.TestCheckTypeSetElemNestedAttrs(resourceFullName, "provider_custom_syniverse_channels.channels.*", map[string]string{
			"name":     selectedChannelName,
			"selected": "true",
		}),
		resource.TestMatchResourceAttr(resourceFullName, "created_at", verify.RFC3339Regexp),
		resource.TestMatchResourceAttr(resourceFullName, "updated_at", verify.RFC3339Regexp),
	)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNoBeta(t)
			acctest.PreCheckNewEnvironment(t)
			acctest.PreCheckSyniverseChannels(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             base.PhoneDeliverySettings_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			{
				Config: testAccPhoneDeliverySettingsConfig_Custom_SyniverseChannels(environmentName, licenseID, resourceName, senderName, syniverseChannelsAuthToken, selectedChannelName),
				Check:  check,
			},
			{
				Config: testAccPhoneDeliverySettingsConfig_Custom_SyniverseChannels(environmentName, licenseID, resourceName, senderName, syniverseChannelsAuthToken, alternateChannelName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceFullName, "provider_custom_syniverse_channels.selected_channel_name", alternateChannelName),
					resource.TestCheckTypeSetElemNestedAttrs(resourceFullName, "provider_custom_syniverse_channels.channels.*", map[string]string{
						"name":     alternateChannelName,
						"selected": "true",
					}),
				),
			},
			{
				ResourceName: resourceFullName,
				ImportStateIdFunc: func() resource.ImportStateIdFunc {
					return func(s *terraform.State) (string, error) {
						rs, ok := s.RootModule().Resources[resourceFullName]
						if !ok {
							return "", fmt.Errorf("resource not found: %s", resourceFullName)
						}

						return fmt.Sprintf("%s/%s", rs.Primary.Attributes["environment_id"], rs.Primary.ID), nil
					}
				}(),
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"provider_custom_syniverse_channels.auth_token",
				},
			},
			{
				Config:  testAccPhoneDeliverySettingsConfig_Custom_SyniverseChannels(environmentName, licenseID, resourceName, senderName, syniverseChannelsAuthToken, selectedChannelName),
				Destroy: true,
			},
			// Errors
			{
				Config:      testAccPhoneDeliverySettingsConfig_Custom_SyniverseChannels(environmentName, licenseID, resourceName, senderName, "unknownauthtoken", selectedChannelName),
				ExpectError: regexp.MustCompile(`Authentication error`),
			},
			{
				Config:      testAccPhoneDeliverySettingsConfig_Custom_SyniverseChannels(environmentName, licenseID, resourceName, senderName, syniverseChannelsAuthToken, resourceName+"-unknownchannel"),
				ExpectError: regexp.MustCompile(`Invalid selected_channel_name`),
			},
		},
	})
}
func TestAccPhoneDeliverySettings_Custom_TwilioMessagingService(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_phone_delivery_settings.%s", resourceName)

	environmentName := acctest.ResourceNameGenEnvironment()

	licenseID := os.Getenv("PINGONE_LICENSE_ID")

	twilioSID := os.Getenv("PINGONE_TWILIO_SID")
	twilioAuthToken := os.Getenv("PINGONE_TWILIO_AUTH_TOKEN")
	messagingServiceId := os.Getenv("PINGONE_TWILIO_MESSAGING_SERVICE_ID")

	name := resourceName

	check := resource.ComposeTestCheckFunc(
		resource.TestMatchResourceAttr(resourceFullName, "id", verify.P1ResourceIDRegexpFullString),
		resource.TestMatchResourceAttr(resourceFullName, "environment_id", verify.P1ResourceIDRegexpFullString),
		resource.TestCheckResourceAttr(resourceFullName, "provider_type", "CUSTOM_TWILIO_MESSAGING_SERVICE"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom_twilio"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom_syniverse"),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom_twilio_messaging_service.sid", twilioSID),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom_twilio_messaging_service.auth_token", twilioAuthToken),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom_twilio_messaging_service.name", name),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom_twilio_messaging_service.selected_messaging_service_id", messagingServiceId),
		resource.TestCheckTypeSetElemNestedAttrs(resourceFullName, "provider_custom_twilio_messaging_service.messaging_services.*", map[string]string{
			"messaging_service_id": messagingServiceId,
			"selected":             "true",
		}),
		resource.TestMatchResourceAttr(resourceFullName, "created_at", verify.RFC3339Regexp),
		resource.TestMatchResourceAttr(resourceFullName, "updated_at", verify.RFC3339Regexp),
	)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNoBeta(t)
			acctest.PreCheckNewEnvironment(t)
			acctest.PreCheckTwilioMessagingService(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             base.PhoneDeliverySettings_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			{
				Config: testAccPhoneDeliverySettingsConfig_Custom_TwilioMessagingService(environmentName, licenseID, resourceName, name, twilioSID, twilioAuthToken, messagingServiceId),
				Check:  check,
			},
			{
				ResourceName: resourceFullName,
				ImportStateIdFunc: func() resource.ImportStateIdFunc {
					return func(s *terraform.State) (string, error) {
						rs, ok := s.RootModule().Resources[resourceFullName]
						if !ok {
							return "", fmt.Errorf("resource not found: %s", resourceFullName)
						}

						return fmt.Sprintf("%s/%s", rs.Primary.Attributes["environment_id"], rs.Primary.ID), nil
					}
				}(),
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"provider_custom_twilio_messaging_service.auth_token",
				},
			},
			{
				Config:  testAccPhoneDeliverySettingsConfig_Custom_TwilioMessagingService(environmentName, licenseID, resourceName, name, twilioSID, twilioAuthToken, messagingServiceId),
				Destroy: true,
			},
			// Errors
			{
				Config:      testAccPhoneDeliverySettingsConfig_Custom_TwilioMessagingService(environmentName, licenseID, resourceName, name, "unknownsid", twilioAuthToken, messagingServiceId),
				ExpectError: regexp.MustCompile(`Authentication error`),
			},
			{
				Config:      testAccPhoneDeliverySettingsConfig_Custom_TwilioMessagingService(environmentName, licenseID, resourceName, name, twilioSID, "unknownauthtoken", messagingServiceId),
				ExpectError: regexp.MustCompile(`Authentication error`),
			},
			{
				Config:      testAccPhoneDeliverySettingsConfig_Custom_TwilioMessagingService(environmentName, licenseID, resourceName, name, twilioSID, twilioAuthToken, "MGunknownmessagingservice"),
				ExpectError: regexp.MustCompile(`Messaging service not found`),
			},
		},
	})
}

func TestAccPhoneDeliverySettings_Custom(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_phone_delivery_settings.%s", resourceName)

	environmentName := acctest.ResourceNameGenEnvironment()

	name := resourceName

	licenseID := os.Getenv("PINGONE_LICENSE_ID")

	fullCheck := func(username, password string) resource.TestCheckFunc {
		return resource.ComposeTestCheckFunc(
			resource.TestMatchResourceAttr(resourceFullName, "id", verify.P1ResourceIDRegexpFullString),
			resource.TestMatchResourceAttr(resourceFullName, "environment_id", verify.P1ResourceIDRegexpFullString),
			resource.TestCheckResourceAttr(resourceFullName, "provider_type", "CUSTOM_PROVIDER"),
			resource.TestCheckResourceAttr(resourceFullName, "provider_custom.name", name),

			resource.TestCheckResourceAttr(resourceFullName, "provider_custom.authentication.method", "BASIC"),
			resource.TestCheckResourceAttr(resourceFullName, "provider_custom.authentication.username", username),
			resource.TestCheckResourceAttr(resourceFullName, "provider_custom.authentication.password", password),
			resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom.authentication.auth_token"),

			resource.TestCheckResourceAttr(resourceFullName, "provider_custom.numbers.#", "3"),
			resource.TestCheckTypeSetElemNestedAttrs(resourceFullName, "provider_custom.numbers.*", map[string]string{
				"available":             "true",
				"capabilities.#":        "2",
				"capabilities.0":        "SMS",
				"capabilities.1":        "VOICE",
				"number":                "+441234567890",
				"selected":              "true",
				"supported_countries.#": "4",
				"supported_countries.0": "DE",
				"supported_countries.1": "FR",
				"supported_countries.2": "GB",
				"supported_countries.3": "US",
				"type":                  "TOLL_FREE",
			}),
			resource.TestCheckTypeSetElemNestedAttrs(resourceFullName, "provider_custom.numbers.*", map[string]string{
				"available":             "false",
				"capabilities.#":        "1",
				"capabilities.0":        "VOICE",
				"number":                "+441234567891",
				"supported_countries.#": "1",
				"supported_countries.0": "US",
				"selected":              "false",
				"type":                  "SHORT_CODE",
			}),
			resource.TestCheckTypeSetElemNestedAttrs(resourceFullName, "provider_custom.numbers.*", map[string]string{
				"available":      "false",
				"capabilities.#": "1",
				"capabilities.0": "SMS",
				"number":         "+441234567892",
				"selected":       "false",
				"type":           "PHONE_NUMBER",
			}),

			resource.TestCheckResourceAttr(resourceFullName, "provider_custom.requests.#", "4"),
			resource.TestCheckTypeSetElemNestedAttrs(resourceFullName, "provider_custom.requests.*", map[string]string{
				"body":                 "{\"from\":\"${from}\",\"message\":\"${message}\",\"to\":\"${to}\"}",
				"delivery_method":      "SMS",
				"headers.%":            "2",
				"headers.content-type": "application/json",
				"headers.testheader":   "testvalue1",
				"method":               "POST",
				"phone_number_format":  "FULL",
				"url":                  "https://pingdevops.com/fake-send-to-test",
			}),
			resource.TestCheckTypeSetElemNestedAttrs(resourceFullName, "provider_custom.requests.*", map[string]string{
				"delivery_method":     "SMS",
				"method":              "GET",
				"headers.%":           "1",
				"headers.testheader":  "testvalue2",
				"phone_number_format": "NUMBER_ONLY",
				"url":                 "https://pingdevops.com/fake-send-to-test?to=${to}&from=${from}&message=${message}",
			}),
			resource.TestCheckTypeSetElemNestedAttrs(resourceFullName, "provider_custom.requests.*", map[string]string{
				"after_tag":            "</Say> <Pause length=\"1\"/>",
				"before_tag":           "<Say>",
				"body":                 "{\"from\":\"${from}\",\"message\":\"${message}\",\"to\":\"${to}\"}",
				"delivery_method":      "VOICE",
				"headers.%":            "2",
				"headers.content-type": "application/json",
				"headers.testheader":   "testvalue3",
				"method":               "POST",
				"phone_number_format":  "FULL",
				"url":                  "https://pingdevops.com/fake-send-to-test",
			}),
			resource.TestCheckTypeSetElemNestedAttrs(resourceFullName, "provider_custom.requests.*", map[string]string{
				"after_tag":           "</Say> <Pause length=\"1\"/>",
				"before_tag":          "<Say>",
				"delivery_method":     "VOICE",
				"headers.%":           "1",
				"headers.testheader":  "testvalue4",
				"method":              "GET",
				"phone_number_format": "NUMBER_ONLY",
				"url":                 "https://pingdevops.com/fake-send-to-test?to=${to}&from=${from}&message=${message}",
			}),

			resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom_twilio"),
			resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom_syniverse"),
			resource.TestMatchResourceAttr(resourceFullName, "created_at", verify.RFC3339Regexp),
			resource.TestMatchResourceAttr(resourceFullName, "updated_at", verify.RFC3339Regexp),
		)
	}

	minimalCheck := resource.ComposeTestCheckFunc(
		resource.TestMatchResourceAttr(resourceFullName, "id", verify.P1ResourceIDRegexpFullString),
		resource.TestMatchResourceAttr(resourceFullName, "environment_id", verify.P1ResourceIDRegexpFullString),
		resource.TestCheckResourceAttr(resourceFullName, "provider_type", "CUSTOM_PROVIDER"),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.name", name),

		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.authentication.method", "BEARER"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom.authentication.username"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom.authentication.password"),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.authentication.auth_token", "testtoken"),

		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom.numbers"),

		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.requests.#", "1"),
		resource.TestCheckTypeSetElemNestedAttrs(resourceFullName, "provider_custom.requests.*", map[string]string{
			"delivery_method": "SMS",
			"method":          "GET",
			"url":             "https://pingdevops.com/fake-send-to-test?to=${to}&message=${message}",
		}),

		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom_twilio"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom_syniverse"),
		resource.TestMatchResourceAttr(resourceFullName, "created_at", verify.RFC3339Regexp),
		resource.TestMatchResourceAttr(resourceFullName, "updated_at", verify.RFC3339Regexp),
	)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckClient(t)
			acctest.PreCheckNewEnvironment(t)
			acctest.PreCheckTestAccFlaky(t)
			acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             base.PhoneDeliverySettings_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// Full + update
			{
				Config: testAccPhoneDeliverySettingsConfig_Custom_Full(environmentName, licenseID, resourceName, name, "initialusername", "initialpassword"),
				Check:  fullCheck("initialusername", "initialpassword"),
			},
			{
				Config: testAccPhoneDeliverySettingsConfig_Custom_Full(environmentName, licenseID, resourceName, name, "updatedusername", "updatedpassword"),
				Check:  fullCheck("updatedusername", "updatedpassword"),
			},
			{
				Config:  testAccPhoneDeliverySettingsConfig_Custom_Full(environmentName, licenseID, resourceName, name, "updatedusername", "updatedpassword"),
				Destroy: true,
			},
			// Minimal
			{
				Config: testAccPhoneDeliverySettingsConfig_Custom_Minimal(environmentName, licenseID, resourceName, name),
				Check:  minimalCheck,
			},
			{
				Config:  testAccPhoneDeliverySettingsConfig_Custom_Minimal(environmentName, licenseID, resourceName, name),
				Destroy: true,
			},
			// update
			{
				Config: testAccPhoneDeliverySettingsConfig_Custom_Full(environmentName, licenseID, resourceName, name, "testusername", "testpassword"),
				Check:  fullCheck("testusername", "testpassword"),
			},
			{
				Config: testAccPhoneDeliverySettingsConfig_Custom_Minimal(environmentName, licenseID, resourceName, name),
				Check:  minimalCheck,
			},
			{
				Config: testAccPhoneDeliverySettingsConfig_Custom_Full(environmentName, licenseID, resourceName, name, "testusername", "testpassword"),
				Check:  fullCheck("testusername", "testpassword"),
			},
			{
				ResourceName: resourceFullName,
				ImportStateIdFunc: func() resource.ImportStateIdFunc {
					return func(s *terraform.State) (string, error) {
						rs, ok := s.RootModule().Resources[resourceFullName]
						if !ok {
							return "", fmt.Errorf("resource not found: %s", resourceFullName)
						}

						return fmt.Sprintf("%s/%s", rs.Primary.Attributes["environment_id"], rs.Primary.ID), nil
					}
				}(),
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"provider_custom.authentication.password",
				},
			},
		},
	})
}

func TestAccPhoneDeliverySettings_Custom_AuthMethods(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_phone_delivery_settings.%s", resourceName)

	environmentName := acctest.ResourceNameGenEnvironment()

	name := resourceName

	licenseID := os.Getenv("PINGONE_LICENSE_ID")

	oauth2ClientCredentialsCheck := resource.ComposeTestCheckFunc(
		resource.TestMatchResourceAttr(resourceFullName, "id", verify.P1ResourceIDRegexpFullString),
		resource.TestMatchResourceAttr(resourceFullName, "environment_id", verify.P1ResourceIDRegexpFullString),
		resource.TestCheckResourceAttr(resourceFullName, "provider_type", "CUSTOM_PROVIDER"),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.name", name),

		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.authentication.method", "OAUTH2"),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.authentication.auth_url", "https://auth.pingone.com/oauth2/token"),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.authentication.grant_type", "CLIENT_CREDENTIALS"),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.authentication.client_id", "testclientid"),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.authentication.client_secret", "testclientsecret"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom.authentication.assertion"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom.authentication.username"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom.authentication.password"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom.authentication.auth_token"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom.authentication.header_name"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom.authentication.header_value"),
		resource.TestMatchResourceAttr(resourceFullName, "provider_custom.authentication.client_authentication_method", regexp.MustCompile(`^(BASIC_AUTH_HEADER|BODY)$`)),
		resource.TestCheckTypeSetElemAttr(resourceFullName, "provider_custom.authentication.scopes.*", "sms:send"),

		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.requests.#", "1"),
		resource.TestCheckTypeSetElemNestedAttrs(resourceFullName, "provider_custom.requests.*", map[string]string{
			"delivery_method":     "SMS",
			"method":              "POST",
			"phone_number_format": "FULL",
			"url":                 "https://pingdevops.com/fake-send-to-test",
		}),

		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom_twilio"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom_syniverse"),
		resource.TestMatchResourceAttr(resourceFullName, "created_at", verify.RFC3339Regexp),
		resource.TestMatchResourceAttr(resourceFullName, "updated_at", verify.RFC3339Regexp),
	)

	oauth2JwtBearerCheck := resource.ComposeTestCheckFunc(
		resource.TestMatchResourceAttr(resourceFullName, "id", verify.P1ResourceIDRegexpFullString),
		resource.TestMatchResourceAttr(resourceFullName, "environment_id", verify.P1ResourceIDRegexpFullString),
		resource.TestCheckResourceAttr(resourceFullName, "provider_type", "CUSTOM_PROVIDER"),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.name", name),

		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.authentication.method", "OAUTH2"),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.authentication.auth_url", "https://auth.pingone.com/oauth2/token"),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.authentication.grant_type", "JWT_BEARER"),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.authentication.assertion", "eyJhbGciOiAiSFMyNTYiLCAidHlwIjogIkpXVCJ9.eyJpc3MiOiAiaHR0cHM6Ly9hdXRoLnBpbmdvbmUuY29tL3Rlc3QiLCAic3ViIjogInRlc3RjbGllbnRpZCIsICJhdWQiOiAiaHR0cHM6Ly9hdXRoLnBpbmdvbmUuY29tL29hdXRoMi90b2tlbiIsICJleHAiOiA5OTk5OTk5OTk5LCAiaWF0IjogMTYwMDAwMDAwMH0.ZmFrZS1zaWduYXR1cmUtZm9yLXRlc3Rpbmc"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom.authentication.client_id"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom.authentication.client_secret"),

		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom_twilio"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom_syniverse"),
		resource.TestMatchResourceAttr(resourceFullName, "updated_at", verify.RFC3339Regexp),
	)

	customHeaderCheck := resource.ComposeTestCheckFunc(
		resource.TestMatchResourceAttr(resourceFullName, "id", verify.P1ResourceIDRegexpFullString),
		resource.TestMatchResourceAttr(resourceFullName, "environment_id", verify.P1ResourceIDRegexpFullString),
		resource.TestCheckResourceAttr(resourceFullName, "provider_type", "CUSTOM_PROVIDER"),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.name", name),

		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.authentication.method", "CUSTOM_HEADER"),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.authentication.header_name", "X-Custom-Auth"),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom.authentication.header_value", "testheadervalue"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom.authentication.username"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom.authentication.password"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom.authentication.auth_token"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom.authentication.auth_url"),

		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom_twilio"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom_syniverse"),
		resource.TestMatchResourceAttr(resourceFullName, "updated_at", verify.RFC3339Regexp),
	)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckClient(t)
			acctest.PreCheckNewEnvironment(t)
			acctest.PreCheckTestAccFlaky(t)
			acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             base.PhoneDeliverySettings_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// OAUTH2 with CLIENT_CREDENTIALS grant type
			{
				Config: testAccPhoneDeliverySettingsConfig_Custom_OAUTH2(environmentName, licenseID, resourceName, name, "CLIENT_CREDENTIALS", "testclientid", "testclientsecret"),
				Check:  oauth2ClientCredentialsCheck,
			},
			// In-place update (scopes change) exercises the Update-path read-back of
			// service-computed parameters like client_authentication_method
			{
				Config: testAccPhoneDeliverySettingsConfig_Custom_OAUTH2_Scopes(environmentName, licenseID, resourceName, name, "CLIENT_CREDENTIALS", "testclientid", "testclientsecret", []string{"sms:send", "voice:send"}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceFullName, "provider_custom.authentication.method", "OAUTH2"),
					resource.TestCheckResourceAttr(resourceFullName, "provider_custom.authentication.grant_type", "CLIENT_CREDENTIALS"),
					resource.TestCheckTypeSetElemAttr(resourceFullName, "provider_custom.authentication.scopes.*", "sms:send"),
					resource.TestCheckTypeSetElemAttr(resourceFullName, "provider_custom.authentication.scopes.*", "voice:send"),
					resource.TestMatchResourceAttr(resourceFullName, "provider_custom.authentication.client_authentication_method", regexp.MustCompile(`^(BASIC_AUTH_HEADER|BODY)$`)),
				),
			},
			{
				Config:  testAccPhoneDeliverySettingsConfig_Custom_OAUTH2(environmentName, licenseID, resourceName, name, "CLIENT_CREDENTIALS", "testclientid", "testclientsecret"),
				Destroy: true,
			},
			// OAUTH2 with JWT_BEARER grant type
			{
				Config: testAccPhoneDeliverySettingsConfig_Custom_OAUTH2(environmentName, licenseID, resourceName, name, "JWT_BEARER", "eyJhbGciOiAiSFMyNTYiLCAidHlwIjogIkpXVCJ9.eyJpc3MiOiAiaHR0cHM6Ly9hdXRoLnBpbmdvbmUuY29tL3Rlc3QiLCAic3ViIjogInRlc3RjbGllbnRpZCIsICJhdWQiOiAiaHR0cHM6Ly9hdXRoLnBpbmdvbmUuY29tL29hdXRoMi90b2tlbiIsICJleHAiOiA5OTk5OTk5OTk5LCAiaWF0IjogMTYwMDAwMDAwMH0.ZmFrZS1zaWduYXR1cmUtZm9yLXRlc3Rpbmc", ""),
				Check:  oauth2JwtBearerCheck,
			},
			{
				Config:  testAccPhoneDeliverySettingsConfig_Custom_OAUTH2(environmentName, licenseID, resourceName, name, "JWT_BEARER", "eyJhbGciOiAiSFMyNTYiLCAidHlwIjogIkpXVCJ9.eyJpc3MiOiAiaHR0cHM6Ly9hdXRoLnBpbmdvbmUuY29tL3Rlc3QiLCAic3ViIjogInRlc3RjbGllbnRpZCIsICJhdWQiOiAiaHR0cHM6Ly9hdXRoLnBpbmdvbmUuY29tL29hdXRoMi90b2tlbiIsICJleHAiOiA5OTk5OTk5OTk5LCAiaWF0IjogMTYwMDAwMDAwMH0.ZmFrZS1zaWduYXR1cmUtZm9yLXRlc3Rpbmc", ""),
				Destroy: true,
			},
			// CUSTOM_HEADER
			{
				Config: testAccPhoneDeliverySettingsConfig_Custom_CUSTOM_HEADER(environmentName, licenseID, resourceName, name, "X-Custom-Auth", "testheadervalue"),
				Check:  customHeaderCheck,
			},
			{
				ResourceName: resourceFullName,
				ImportStateIdFunc: func() resource.ImportStateIdFunc {
					return func(s *terraform.State) (string, error) {
						rs, ok := s.RootModule().Resources[resourceFullName]
						if !ok {
							return "", fmt.Errorf("resource not found: %s", resourceFullName)
						}

						return fmt.Sprintf("%s/%s", rs.Primary.Attributes["environment_id"], rs.Primary.ID), nil
					}
				}(),
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"provider_custom.authentication.header_value",
				},
			},
			{
				Config:  testAccPhoneDeliverySettingsConfig_Custom_CUSTOM_HEADER(environmentName, licenseID, resourceName, name, "X-Custom-Auth", "testheadervalue"),
				Destroy: true,
			},
			// Errors
			{
				Config:      testAccPhoneDeliverySettingsConfig_Custom_OAUTH2_MissingAuthUrl(environmentName, licenseID, resourceName, name),
				ExpectError: regexp.MustCompile(`Missing required argument`),
			},
			{
				Config:      testAccPhoneDeliverySettingsConfig_Custom_CUSTOM_HEADER_MissingHeaderValue(environmentName, licenseID, resourceName, name),
				ExpectError: regexp.MustCompile(`Missing required argument`),
			},
			{
				Config:      testAccPhoneDeliverySettingsConfig_Custom_OAUTH2_ClientIdWithJwtBearer(environmentName, licenseID, resourceName, name),
				ExpectError: regexp.MustCompile(`Invalid argument combination`),
			},
		},
	})
}

func TestAccPhoneDeliverySettings_BadParameters(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_phone_delivery_settings.%s", resourceName)

	environmentName := acctest.ResourceNameGenEnvironment()

	name := resourceName

	licenseID := os.Getenv("PINGONE_LICENSE_ID")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNewEnvironment(t)
			acctest.PreCheckNoBeta(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             base.PhoneDeliverySettings_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			// Configure
			{
				Config: testAccPhoneDeliverySettingsConfig_NewEnv(environmentName, licenseID, resourceName, name),
			},
			// Errors
			{
				ResourceName: resourceFullName,
				ImportState:  true,
				ExpectError:  regexp.MustCompile(`Unexpected Import Identifier`),
			},
			{
				ResourceName:  resourceFullName,
				ImportStateId: "/",
				ImportState:   true,
				ExpectError:   regexp.MustCompile(`Unexpected Import Identifier`),
			},
			{
				ResourceName:  resourceFullName,
				ImportStateId: "badformat/badformat",
				ImportState:   true,
				ExpectError:   regexp.MustCompile(`Unexpected Import Identifier`),
			},
		},
	})
}

func testAccPhoneDeliverySettingsConfig_NewEnv(environmentName, licenseID, resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_phone_delivery_settings" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id

  provider_custom = {
    name = "%[4]s"

    authentication = {
      method     = "BEARER"
      auth_token = "testtoken"
    }

    requests = [
      {
        delivery_method     = "SMS"
        method              = "GET"
        phone_number_format = "FULL"
        url                 = "https://pingdevops.com/fake-send-to-test?to=$${to}&message=$${message}"
      }
    ]
  }
}`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, resourceName, name)
}

func testAccPhoneDeliverySettingsConfig_Custom_Twilio(environmentName, licenseID, resourceName, twilioSID, twilioAuthToken, number string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_phone_delivery_settings" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id

  provider_custom_twilio = {
    sid        = "%[4]s"
    auth_token = "%[5]s"

    selected_numbers = [
      {
        number = "%[6]s"
        type   = "PHONE_NUMBER"
      }
    ]
  }
}`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, resourceName, twilioSID, twilioAuthToken, number)
}

func testAccPhoneDeliverySettingsConfig_Custom_Syniverse(environmentName, licenseID, resourceName, syniverseAuthToken, number string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_phone_delivery_settings" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id

  provider_custom_syniverse = {
    auth_token = "%[4]s"

    selected_numbers = [
      {
        number = "%[5]s"
        type   = "PHONE_NUMBER"
      }
    ]
  }
}`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, resourceName, syniverseAuthToken, number)
}

func testAccPhoneDeliverySettingsConfig_Custom_SyniverseChannels(environmentName, licenseID, resourceName, senderName, syniverseChannelsAuthToken, selectedChannelName string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_phone_delivery_settings" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id

  provider_custom_syniverse_channels = {
    name                  = "%[4]s"
    auth_token            = "%[5]s"
    selected_channel_name = "%[6]s"
  }
}`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, resourceName, senderName, syniverseChannelsAuthToken, selectedChannelName)
}

func testAccPhoneDeliverySettingsConfig_Custom_TwilioMessagingService(environmentName, licenseID, resourceName, name, twilioSID, twilioAuthToken, messagingServiceId string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_phone_delivery_settings" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id

  provider_custom_twilio_messaging_service = {
    name       = "%[4]s"
    sid        = "%[5]s"
    auth_token = "%[6]s"

    selected_messaging_service_id = "%[7]s"
  }
}`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, resourceName, name, twilioSID, twilioAuthToken, messagingServiceId)
}

func testAccPhoneDeliverySettingsConfig_Custom_Full(environmentName, licenseID, resourceName, name string, username string, password string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_phone_delivery_settings" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id

  provider_custom = {
    name = "%[4]s"

    authentication = {
      method   = "BASIC"
      username = "%[5]s"
      password = "%[6]s"
    }

    numbers = [
      {
        available           = "true"
        capabilities        = ["VOICE", "SMS"]
        number              = "+441234567890"
        selected            = "true"
        supported_countries = ["US", "FR", "GB", "DE"]
        type                = "TOLL_FREE"
      },

      {
        capabilities        = ["VOICE"]
        number              = "+441234567891"
        supported_countries = ["US"]
        type                = "SHORT_CODE"
      },

      {
        available    = "false"
        capabilities = ["SMS"]
        number       = "+441234567892"
        selected     = "false"
        type         = "PHONE_NUMBER"
      }
    ]

    requests = [
      {
        body = jsonencode({
          "to"      = "$${to}",
          "from"    = "$${from}",
          "message" = "$${message}"
        })
        delivery_method = "SMS"
        headers = {
          "content-type" = "application/json",
          testheader     = "testvalue1",
        }
        method              = "POST"
        phone_number_format = "FULL"
        url                 = "https://pingdevops.com/fake-send-to-test"
      },

      {
        delivery_method = "SMS"
        headers = {
          testheader = "testvalue2",
        }
        method              = "GET"
        phone_number_format = "NUMBER_ONLY"
        url                 = "https://pingdevops.com/fake-send-to-test?to=$${to}&from=$${from}&message=$${message}"
      },

      {
        after_tag  = "</Say> <Pause length=\"1\"/>"
        before_tag = "<Say>"
        body = jsonencode({
          "to"      = "$${to}",
          "from"    = "$${from}",
          "message" = "$${message}"
        })
        delivery_method = "VOICE"
        headers = {
          "content-type" = "application/json",
          testheader     = "testvalue3",
        }
        method              = "POST"
        phone_number_format = "FULL"
        url                 = "https://pingdevops.com/fake-send-to-test"
      },

      {
        after_tag       = "</Say> <Pause length=\"1\"/>"
        before_tag      = "<Say>"
        delivery_method = "VOICE"
        headers = {
          testheader = "testvalue4",
        }
        method              = "GET"
        phone_number_format = "NUMBER_ONLY"
        url                 = "https://pingdevops.com/fake-send-to-test?to=$${to}&from=$${from}&message=$${message}"
      }
    ]
  }
}`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, resourceName, name, username, password)
}

func testAccPhoneDeliverySettingsConfig_Custom_Minimal(environmentName, licenseID, resourceName, name string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_phone_delivery_settings" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id

  provider_custom = {
    name = "%[4]s"

    authentication = {
      method     = "BEARER"
      auth_token = "testtoken"
    }

    requests = [
      {
        delivery_method     = "SMS"
        method              = "GET"
        phone_number_format = "FULL"
        url                 = "https://pingdevops.com/fake-send-to-test?to=$${to}&message=$${message}"
      }
    ]
  }
}`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, resourceName, name)
}

func testAccPhoneDeliverySettingsConfig_Custom_OAUTH2(environmentName, licenseID, resourceName, name, grantType, credential1, credential2 string) string {
	return testAccPhoneDeliverySettingsConfig_Custom_OAUTH2_Scopes(environmentName, licenseID, resourceName, name, grantType, credential1, credential2, []string{"sms:send"})
}

func testAccPhoneDeliverySettingsConfig_Custom_OAUTH2_Scopes(environmentName, licenseID, resourceName, name, grantType, credential1, credential2 string, scopes []string) string {
	scopesList := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		scopesList = append(scopesList, fmt.Sprintf("%q", scope))
	}

	authentication := fmt.Sprintf(`
    authentication = {
      method     = "OAUTH2"
      auth_url   = "https://auth.pingone.com/oauth2/token"
      grant_type = "%[1]s"
%[2]s%[3]s      scopes     = [%[4]s]
    }`, grantType, credential1Block(grantType, credential1), credential2Block(grantType, credential2), strings.Join(scopesList, ", "))

	return fmt.Sprintf(`
	%[1]s

resource "pingone_phone_delivery_settings" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id

  provider_custom = {
    name = "%[4]s"
%[5]s

    requests = [
      {
        body = jsonencode({
          "to"      = "$${to}",
          "from"    = "$${from}",
          "message" = "$${message}"
        })
        delivery_method = "SMS"
        headers = {
          "content-type" = "application/json",
        }
        method              = "POST"
        phone_number_format = "FULL"
        url                 = "https://pingdevops.com/fake-send-to-test"
      }
    ]
  }
}`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, resourceName, name, authentication)
}

func credential1Block(grantType, credential1 string) string {
	if grantType == "JWT_BEARER" {
		return fmt.Sprintf("      assertion  = \"%[1]s\"\n", credential1)
	}
	return fmt.Sprintf("      client_id  = \"%[1]s\"\n", credential1)
}

func credential2Block(grantType, credential2 string) string {
	if grantType == "JWT_BEARER" {
		return ""
	}
	return fmt.Sprintf("      client_secret = \"%[1]s\"\n", credential2)
}

func testAccPhoneDeliverySettingsConfig_Custom_CUSTOM_HEADER(environmentName, licenseID, resourceName, name, headerName, headerValue string) string {
	return fmt.Sprintf(`
	%[1]s

resource "pingone_phone_delivery_settings" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id

  provider_custom = {
    name = "%[4]s"

    authentication = {
      method       = "CUSTOM_HEADER"
      header_name  = "%[5]s"
      header_value = "%[6]s"
    }

    requests = [
      {
        delivery_method     = "SMS"
        method              = "GET"
        phone_number_format = "FULL"
        url                 = "https://pingdevops.com/fake-send-to-test?to=$${to}&message=$${message}"
      }
    ]
  }
}`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, resourceName, name, headerName, headerValue)
}

func testAccPhoneDeliverySettingsConfig_Custom_OAUTH2_MissingAuthUrl(environmentName, licenseID, resourceName, name string) string {
	return fmt.Sprintf(`
	%[1]s

resource "pingone_phone_delivery_settings" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id

  provider_custom = {
    name = "%[4]s"

    authentication = {
      method        = "OAUTH2"
      grant_type    = "CLIENT_CREDENTIALS"
      client_id     = "testclientid"
      client_secret = "testclientsecret"
    }

    requests = [
      {
        delivery_method     = "SMS"
        method              = "GET"
        phone_number_format = "FULL"
        url                 = "https://pingdevops.com/fake-send-to-test?to=$${to}&message=$${message}"
      }
    ]
  }
}`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, resourceName, name)
}

func testAccPhoneDeliverySettingsConfig_Custom_CUSTOM_HEADER_MissingHeaderValue(environmentName, licenseID, resourceName, name string) string {
	return fmt.Sprintf(`
	%[1]s

resource "pingone_phone_delivery_settings" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id

  provider_custom = {
    name = "%[4]s"

    authentication = {
      method      = "CUSTOM_HEADER"
      header_name = "X-Custom-Auth"
    }

    requests = [
      {
        delivery_method     = "SMS"
        method              = "GET"
        phone_number_format = "FULL"
        url                 = "https://pingdevops.com/fake-send-to-test?to=$${to}&message=$${message}"
      }
    ]
  }
}`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, resourceName, name)
}

func testAccPhoneDeliverySettingsConfig_Custom_OAUTH2_ClientIdWithJwtBearer(environmentName, licenseID, resourceName, name string) string {
	return fmt.Sprintf(`
	%[1]s

resource "pingone_phone_delivery_settings" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id

  provider_custom = {
    name = "%[4]s"

    authentication = {
      method     = "OAUTH2"
      auth_url   = "https://auth.pingone.com/oauth2/token"
      grant_type = "JWT_BEARER"
      assertion  = "eyJhbGciOiAiSFMyNTYiLCAidHlwIjogIkpXVCJ9.eyJpc3MiOiAiaHR0cHM6Ly9hdXRoLnBpbmdvbmUuY29tL3Rlc3QiLCAic3ViIjogInRlc3RjbGllbnRpZCIsICJhdWQiOiAiaHR0cHM6Ly9hdXRoLnBpbmdvbmUuY29tL29hdXRoMi90b2tlbiIsICJleHAiOiA5OTk5OTk5OTk5LCAiaWF0IjogMTYwMDAwMDAwMH0.ZmFrZS1zaWduYXR1cmUtZm9yLXRlc3Rpbmc"
      client_id  = "testclientid"
    }

    requests = [
      {
        delivery_method     = "SMS"
        method              = "GET"
        phone_number_format = "FULL"
        url                 = "https://pingdevops.com/fake-send-to-test?to=$${to}&message=$${message}"
      }
    ]
  }
}`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, resourceName, name)
}

func TestAccPhoneDeliverySettings_Custom_TwilioVerify(t *testing.T) {
	t.Parallel()

	resourceName := acctest.ResourceNameGen()
	resourceFullName := fmt.Sprintf("pingone_phone_delivery_settings.%s", resourceName)

	environmentName := acctest.ResourceNameGenEnvironment()

	licenseID := os.Getenv("PINGONE_LICENSE_ID")

	twilioSID := os.Getenv("PINGONE_TWILIO_SID")
	twilioAuthToken := os.Getenv("PINGONE_TWILIO_AUTH_TOKEN")
	verifyServiceId := os.Getenv("PINGONE_TWILIO_VERIFY_SERVICE_ID")

	check := resource.ComposeTestCheckFunc(
		resource.TestMatchResourceAttr(resourceFullName, "id", verify.P1ResourceIDRegexpFullString),
		resource.TestMatchResourceAttr(resourceFullName, "environment_id", verify.P1ResourceIDRegexpFullString),
		resource.TestCheckResourceAttr(resourceFullName, "provider_type", "CUSTOM_TWILIO_VERIFY"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom_twilio"),
		resource.TestCheckNoResourceAttr(resourceFullName, "provider_custom_syniverse"),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom_twilio_verify.sid", twilioSID),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom_twilio_verify.auth_token", twilioAuthToken),
		resource.TestCheckResourceAttr(resourceFullName, "provider_custom_twilio_verify.verify_service_id", verifyServiceId),
		resource.TestMatchResourceAttr(resourceFullName, "created_at", verify.RFC3339Regexp),
		resource.TestMatchResourceAttr(resourceFullName, "updated_at", verify.RFC3339Regexp),
	)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckNoTestAccFlaky(t)
			acctest.PreCheckClient(t)
			acctest.PreCheckNoBeta(t)
			acctest.PreCheckNewEnvironment(t)
			acctest.PreCheckTwilioVerify(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             base.PhoneDeliverySettings_CheckDestroy,
		ErrorCheck:               acctest.ErrorCheck(t),
		Steps: []resource.TestStep{
			{
				Config: testAccPhoneDeliverySettingsConfig_Custom_TwilioVerify(environmentName, licenseID, resourceName, twilioSID, twilioAuthToken, verifyServiceId),
				Check:  check,
			},
			{
				ResourceName: resourceFullName,
				ImportStateIdFunc: func() resource.ImportStateIdFunc {
					return func(s *terraform.State) (string, error) {
						rs, ok := s.RootModule().Resources[resourceFullName]
						if !ok {
							return "", fmt.Errorf("resource not found: %s", resourceFullName)
						}

						return fmt.Sprintf("%s/%s", rs.Primary.Attributes["environment_id"], rs.Primary.ID), nil
					}
				}(),
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"provider_custom_twilio_verify.auth_token",
				},
			},
			{
				Config:  testAccPhoneDeliverySettingsConfig_Custom_TwilioVerify(environmentName, licenseID, resourceName, twilioSID, twilioAuthToken, verifyServiceId),
				Destroy: true,
			},
			// Errors
			{
				Config:      testAccPhoneDeliverySettingsConfig_Custom_TwilioVerify(environmentName, licenseID, resourceName, "unknownsid", twilioAuthToken, verifyServiceId),
				ExpectError: regexp.MustCompile(`Authentication error`),
			},
			{
				Config:      testAccPhoneDeliverySettingsConfig_Custom_TwilioVerify(environmentName, licenseID, resourceName, twilioSID, "unknownauthtoken", verifyServiceId),
				ExpectError: regexp.MustCompile(`Authentication error`),
			},
			{
				Config:      testAccPhoneDeliverySettingsConfig_Custom_TwilioVerify(environmentName, licenseID, resourceName, twilioSID, twilioAuthToken, "unknownverifyserviceid"),
				ExpectError: regexp.MustCompile(`Authentication error`),
			},
		},
	})
}

func testAccPhoneDeliverySettingsConfig_Custom_TwilioVerify(environmentName, licenseID, resourceName, twilioSID, twilioAuthToken, verifyServiceId string) string {
	return fmt.Sprintf(`
		%[1]s

resource "pingone_phone_delivery_settings" "%[3]s" {
  environment_id = pingone_environment.%[2]s.id

  provider_custom_twilio_verify = {
    sid               = "%[4]s"
    auth_token        = "%[5]s"
    verify_service_id = "%[6]s"
  }
}`, acctestlegacysdk.MinimalSandboxEnvironment(environmentName, licenseID), environmentName, resourceName, twilioSID, twilioAuthToken, verifyServiceId)
}
