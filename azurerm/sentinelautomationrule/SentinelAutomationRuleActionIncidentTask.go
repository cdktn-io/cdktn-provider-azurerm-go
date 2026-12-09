// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sentinelautomationrule


type SentinelAutomationRuleActionIncidentTask struct {
	// The execution order of this action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#order SentinelAutomationRule#order}
	Order *float64 `field:"required" json:"order" yaml:"order"`
	// The title of the incident task.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#title SentinelAutomationRule#title}
	Title *string `field:"required" json:"title" yaml:"title"`
	// The description of the incident task.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#description SentinelAutomationRule#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
}

