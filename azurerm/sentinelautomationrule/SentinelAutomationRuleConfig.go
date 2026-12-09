// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sentinelautomationrule

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type SentinelAutomationRuleConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// The display name which should be used for this Sentinel Automation Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#display_name SentinelAutomationRule#display_name}
	DisplayName *string `field:"required" json:"displayName" yaml:"displayName"`
	// The ID of the Log Analytics Workspace where this Sentinel applies to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#log_analytics_workspace_id SentinelAutomationRule#log_analytics_workspace_id}
	LogAnalyticsWorkspaceId *string `field:"required" json:"logAnalyticsWorkspaceId" yaml:"logAnalyticsWorkspaceId"`
	// The UUID which should be used for this Sentinel Automation Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#name SentinelAutomationRule#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The order of this Sentinel Automation Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#order SentinelAutomationRule#order}
	Order *float64 `field:"required" json:"order" yaml:"order"`
	// action_incident block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#action_incident SentinelAutomationRule#action_incident}
	ActionIncident interface{} `field:"optional" json:"actionIncident" yaml:"actionIncident"`
	// action_incident_task block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#action_incident_task SentinelAutomationRule#action_incident_task}
	ActionIncidentTask interface{} `field:"optional" json:"actionIncidentTask" yaml:"actionIncidentTask"`
	// action_playbook block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#action_playbook SentinelAutomationRule#action_playbook}
	ActionPlaybook interface{} `field:"optional" json:"actionPlaybook" yaml:"actionPlaybook"`
	// A JSON array of one or more condition JSON objects as is defined [here](https://learn.microsoft.com/rest/api/securityinsights/preview/automation-rules/create-or-update?tabs=HTTP#automationruletriggeringlogic).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#condition_json SentinelAutomationRule#condition_json}
	ConditionJson *string `field:"optional" json:"conditionJson" yaml:"conditionJson"`
	// Whether this Sentinel Automation Rule is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#enabled SentinelAutomationRule#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// The time in RFC3339 format of kind `UTC` that determines when this Automation Rule should expire and be disabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#expiration SentinelAutomationRule#expiration}
	Expiration *string `field:"optional" json:"expiration" yaml:"expiration"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#id SentinelAutomationRule#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#timeouts SentinelAutomationRule#timeouts}
	Timeouts *SentinelAutomationRuleTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// What triggers this automation rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#triggers_on SentinelAutomationRule#triggers_on}
	TriggersOn *string `field:"optional" json:"triggersOn" yaml:"triggersOn"`
	// When this automation rule will be triggered.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_automation_rule#triggers_when SentinelAutomationRule#triggers_when}
	TriggersWhen *string `field:"optional" json:"triggersWhen" yaml:"triggersWhen"`
}

