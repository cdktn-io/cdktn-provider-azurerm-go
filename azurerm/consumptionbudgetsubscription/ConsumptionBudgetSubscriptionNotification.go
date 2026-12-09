// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package consumptionbudgetsubscription


type ConsumptionBudgetSubscriptionNotification struct {
	// The comparison operator for the notification.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/consumption_budget_subscription#operator ConsumptionBudgetSubscription#operator}
	Operator *string `field:"required" json:"operator" yaml:"operator"`
	// Threshold value associated with a notification. Notification is sent when the cost exceeds the threshold. This is a percentage.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/consumption_budget_subscription#threshold ConsumptionBudgetSubscription#threshold}
	Threshold *float64 `field:"required" json:"threshold" yaml:"threshold"`
	// A list of email addresses to send the budget notification to when the threshold is exceeded.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/consumption_budget_subscription#contact_emails ConsumptionBudgetSubscription#contact_emails}
	ContactEmails *[]*string `field:"optional" json:"contactEmails" yaml:"contactEmails"`
	// A list of Action Group IDs to send the budget notification to when the threshold is exceeded.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/consumption_budget_subscription#contact_groups ConsumptionBudgetSubscription#contact_groups}
	ContactGroups *[]*string `field:"optional" json:"contactGroups" yaml:"contactGroups"`
	// A list of contact roles to send the budget notification to when the threshold is exceeded.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/consumption_budget_subscription#contact_roles ConsumptionBudgetSubscription#contact_roles}
	ContactRoles *[]*string `field:"optional" json:"contactRoles" yaml:"contactRoles"`
	// Whether the notification is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/consumption_budget_subscription#enabled ConsumptionBudgetSubscription#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// The type of threshold for the notification. This determines whether the notification is triggered by forecasted or actual costs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/consumption_budget_subscription#threshold_type ConsumptionBudgetSubscription#threshold_type}
	ThresholdType *string `field:"optional" json:"thresholdType" yaml:"thresholdType"`
}

