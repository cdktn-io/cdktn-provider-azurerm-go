// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadogmonitortagrule


type DatadogMonitorTagRuleMetricFilter struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/datadog_monitor_tag_rule#action DatadogMonitorTagRule#action}.
	Action *string `field:"required" json:"action" yaml:"action"`
	// Name of the Tag.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/datadog_monitor_tag_rule#name DatadogMonitorTagRule#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Value of the Tag.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/datadog_monitor_tag_rule#value DatadogMonitorTagRule#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

