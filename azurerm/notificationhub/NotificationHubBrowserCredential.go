// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package notificationhub


type NotificationHubBrowserCredential struct {
	// The subject name of web push.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/notification_hub#subject NotificationHub#subject}
	Subject *string `field:"required" json:"subject" yaml:"subject"`
	// The Voluntary Application Server Identification (VAPID) private key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/notification_hub#vapid_private_key NotificationHub#vapid_private_key}
	VapidPrivateKey *string `field:"required" json:"vapidPrivateKey" yaml:"vapidPrivateKey"`
	// The Voluntary Application Server Identification (VAPID) public key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/notification_hub#vapid_public_key NotificationHub#vapid_public_key}
	VapidPublicKey *string `field:"required" json:"vapidPublicKey" yaml:"vapidPublicKey"`
}

