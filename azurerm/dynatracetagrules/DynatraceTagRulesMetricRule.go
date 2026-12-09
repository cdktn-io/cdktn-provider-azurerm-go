// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dynatracetagrules


type DynatraceTagRulesMetricRule struct {
	// filtering_tag block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dynatrace_tag_rules#filtering_tag DynatraceTagRules#filtering_tag}
	FilteringTag interface{} `field:"optional" json:"filteringTag" yaml:"filteringTag"`
	// If sending metrics is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dynatrace_tag_rules#sending_metrics_enabled DynatraceTagRules#sending_metrics_enabled}
	SendingMetricsEnabled interface{} `field:"optional" json:"sendingMetricsEnabled" yaml:"sendingMetricsEnabled"`
}

