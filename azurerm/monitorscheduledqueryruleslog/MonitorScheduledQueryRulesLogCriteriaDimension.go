// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitorscheduledqueryruleslog


type MonitorScheduledQueryRulesLogCriteriaDimension struct {
	// Name of the dimension.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_scheduled_query_rules_log#name MonitorScheduledQueryRulesLog#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// List of dimension values.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_scheduled_query_rules_log#values MonitorScheduledQueryRulesLog#values}
	Values *[]*string `field:"required" json:"values" yaml:"values"`
	// Operator for dimension values.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_scheduled_query_rules_log#operator MonitorScheduledQueryRulesLog#operator}
	Operator *string `field:"optional" json:"operator" yaml:"operator"`
}

