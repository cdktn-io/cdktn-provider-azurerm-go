// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadogmonitortagrule


type DatadogMonitorTagRuleLog struct {
	// Whether AAD logs should be sent for the Monitor resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/datadog_monitor_tag_rule#aad_log_enabled DatadogMonitorTagRule#aad_log_enabled}
	AadLogEnabled interface{} `field:"optional" json:"aadLogEnabled" yaml:"aadLogEnabled"`
	// filter block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/datadog_monitor_tag_rule#filter DatadogMonitorTagRule#filter}
	Filter interface{} `field:"optional" json:"filter" yaml:"filter"`
	// Whether Azure resource logs should be sent for the Monitor resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/datadog_monitor_tag_rule#resource_log_enabled DatadogMonitorTagRule#resource_log_enabled}
	ResourceLogEnabled interface{} `field:"optional" json:"resourceLogEnabled" yaml:"resourceLogEnabled"`
	// Whether Azure subscription logs should be sent for the Monitor resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/datadog_monitor_tag_rule#subscription_log_enabled DatadogMonitorTagRule#subscription_log_enabled}
	SubscriptionLogEnabled interface{} `field:"optional" json:"subscriptionLogEnabled" yaml:"subscriptionLogEnabled"`
}

