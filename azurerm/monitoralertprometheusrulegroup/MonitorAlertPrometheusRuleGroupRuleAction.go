// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitoralertprometheusrulegroup


type MonitorAlertPrometheusRuleGroupRuleAction struct {
	// The resource ID of the monitor action group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_alert_prometheus_rule_group#action_group_id MonitorAlertPrometheusRuleGroup#action_group_id}
	ActionGroupId *string `field:"required" json:"actionGroupId" yaml:"actionGroupId"`
	// The properties of an action group object.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_alert_prometheus_rule_group#action_properties MonitorAlertPrometheusRuleGroup#action_properties}
	ActionProperties *map[string]*string `field:"optional" json:"actionProperties" yaml:"actionProperties"`
}

