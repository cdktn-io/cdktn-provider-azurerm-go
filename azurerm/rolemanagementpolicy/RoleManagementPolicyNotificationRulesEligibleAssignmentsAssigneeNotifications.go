// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package rolemanagementpolicy


type RoleManagementPolicyNotificationRulesEligibleAssignmentsAssigneeNotifications struct {
	// Whether the default recipients should receive these notifications.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/role_management_policy#default_recipients RoleManagementPolicy#default_recipients}
	DefaultRecipients interface{} `field:"required" json:"defaultRecipients" yaml:"defaultRecipients"`
	// What level of notifications should be sent.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/role_management_policy#notification_level RoleManagementPolicy#notification_level}
	NotificationLevel *string `field:"required" json:"notificationLevel" yaml:"notificationLevel"`
	// A list of additional email addresses that will receive these notifications.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/role_management_policy#additional_recipients RoleManagementPolicy#additional_recipients}
	AdditionalRecipients *[]*string `field:"optional" json:"additionalRecipients" yaml:"additionalRecipients"`
}

