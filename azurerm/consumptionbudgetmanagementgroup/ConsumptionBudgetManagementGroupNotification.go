// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package consumptionbudgetmanagementgroup


type ConsumptionBudgetManagementGroupNotification struct {
	// A list of email addresses to send the budget notification to when the threshold is exceeded.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/consumption_budget_management_group#contact_emails ConsumptionBudgetManagementGroup#contact_emails}
	ContactEmails *[]*string `field:"required" json:"contactEmails" yaml:"contactEmails"`
	// The comparison operator for the notification.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/consumption_budget_management_group#operator ConsumptionBudgetManagementGroup#operator}
	Operator *string `field:"required" json:"operator" yaml:"operator"`
	// Threshold value associated with a notification.
	//
	// Notification is sent when the cost exceeds the threshold. It is always percent and has to be between 0 and 1000.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/consumption_budget_management_group#threshold ConsumptionBudgetManagementGroup#threshold}
	Threshold *float64 `field:"required" json:"threshold" yaml:"threshold"`
	// Whether the notification should be enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/consumption_budget_management_group#enabled ConsumptionBudgetManagementGroup#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// The type of threshold for the notification.
	//
	// This determines whether the notification is triggered by forecasted costs or actual costs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/consumption_budget_management_group#threshold_type ConsumptionBudgetManagementGroup#threshold_type}
	ThresholdType *string `field:"optional" json:"thresholdType" yaml:"thresholdType"`
}

