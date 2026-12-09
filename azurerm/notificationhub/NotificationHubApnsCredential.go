// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package notificationhub


type NotificationHubApnsCredential struct {
	// The Application Mode which defines which server the APNS Messages should be sent to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/notification_hub#application_mode NotificationHub#application_mode}
	ApplicationMode *string `field:"required" json:"applicationMode" yaml:"applicationMode"`
	// The Bundle ID of the iOS/macOS application to send push notifications for, such as `com.hashicorp.example`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/notification_hub#bundle_id NotificationHub#bundle_id}
	BundleId *string `field:"required" json:"bundleId" yaml:"bundleId"`
	// The Apple Push Notifications Service (APNS) Key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/notification_hub#key_id NotificationHub#key_id}
	KeyId *string `field:"required" json:"keyId" yaml:"keyId"`
	// The ID of the team the Token belongs to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/notification_hub#team_id NotificationHub#team_id}
	TeamId *string `field:"required" json:"teamId" yaml:"teamId"`
	// The Push Token associated with the Apple Developer Account.
	//
	// This is the contents of the `key` downloaded from [the Apple Developer Portal](https://developer.apple.com/account/ios/authkey/) between the `-----BEGIN PRIVATE KEY-----` and `-----END PRIVATE KEY-----` blocks.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/notification_hub#token NotificationHub#token}
	Token *string `field:"required" json:"token" yaml:"token"`
}

