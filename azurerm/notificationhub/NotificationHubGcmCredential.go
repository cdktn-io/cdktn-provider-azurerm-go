// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package notificationhub


type NotificationHubGcmCredential struct {
	// The API Key associated with the Google Cloud Messaging service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/notification_hub#api_key NotificationHub#api_key}
	ApiKey *string `field:"required" json:"apiKey" yaml:"apiKey"`
}

