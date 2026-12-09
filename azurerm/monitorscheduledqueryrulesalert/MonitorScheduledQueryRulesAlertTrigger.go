// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitorscheduledqueryrulesalert


type MonitorScheduledQueryRulesAlertTrigger struct {
	// Evaluation operation for rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_scheduled_query_rules_alert#operator MonitorScheduledQueryRulesAlert#operator}
	Operator *string `field:"required" json:"operator" yaml:"operator"`
	// Result or count threshold based on which rule should be triggered.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_scheduled_query_rules_alert#threshold MonitorScheduledQueryRulesAlert#threshold}
	Threshold *float64 `field:"required" json:"threshold" yaml:"threshold"`
	// metric_trigger block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_scheduled_query_rules_alert#metric_trigger MonitorScheduledQueryRulesAlert#metric_trigger}
	MetricTrigger *MonitorScheduledQueryRulesAlertTriggerMetricTrigger `field:"optional" json:"metricTrigger" yaml:"metricTrigger"`
}

