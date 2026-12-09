// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sentinelautomationrule


type SentinelAutomationRuleActionIncident struct {
	// The execution order of this action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#order SentinelAutomationRule#order}
	Order *float64 `field:"required" json:"order" yaml:"order"`
	// The classification of the incident, when closing it.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#classification SentinelAutomationRule#classification}
	Classification *string `field:"optional" json:"classification" yaml:"classification"`
	// The comment why the incident is to be closed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#classification_comment SentinelAutomationRule#classification_comment}
	ClassificationComment *string `field:"optional" json:"classificationComment" yaml:"classificationComment"`
	// A list of labels to add to the incident.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#labels SentinelAutomationRule#labels}
	Labels *[]*string `field:"optional" json:"labels" yaml:"labels"`
	// The object ID of the entity this incident is assigned to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#owner_id SentinelAutomationRule#owner_id}
	OwnerId *string `field:"optional" json:"ownerId" yaml:"ownerId"`
	// The severity to add to the incident.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#severity SentinelAutomationRule#severity}
	Severity *string `field:"optional" json:"severity" yaml:"severity"`
	// The status to set to the incident.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#status SentinelAutomationRule#status}
	Status *string `field:"optional" json:"status" yaml:"status"`
}

