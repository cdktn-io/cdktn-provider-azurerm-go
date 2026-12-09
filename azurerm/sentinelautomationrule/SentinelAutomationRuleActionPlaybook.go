// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sentinelautomationrule


type SentinelAutomationRuleActionPlaybook struct {
	// The ID of the Logic App that defines the playbook's logic.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#logic_app_id SentinelAutomationRule#logic_app_id}
	LogicAppId *string `field:"required" json:"logicAppId" yaml:"logicAppId"`
	// The execution order of this action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#order SentinelAutomationRule#order}
	Order *float64 `field:"required" json:"order" yaml:"order"`
	// The ID of the Tenant that owns the playbook.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#tenant_id SentinelAutomationRule#tenant_id}
	TenantId *string `field:"optional" json:"tenantId" yaml:"tenantId"`
}

