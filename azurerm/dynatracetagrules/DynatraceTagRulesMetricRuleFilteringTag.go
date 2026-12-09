// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dynatracetagrules


type DynatraceTagRulesMetricRuleFilteringTag struct {
	// Action of the filtering tag.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dynatrace_tag_rules#action DynatraceTagRules#action}
	Action *string `field:"required" json:"action" yaml:"action"`
	// Name of the filtering tag.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dynatrace_tag_rules#name DynatraceTagRules#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Value of the filtering tag.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dynatrace_tag_rules#value DynatraceTagRules#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

