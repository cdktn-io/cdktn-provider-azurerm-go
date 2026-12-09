// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package newrelictagrule


type NewRelicTagRuleMetricTagFilter struct {
	// Valid actions for a filtering tag. Exclusion takes priority over inclusion.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/new_relic_tag_rule#action NewRelicTagRule#action}
	Action *string `field:"required" json:"action" yaml:"action"`
	// The name (also known as the key) of the tag.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/new_relic_tag_rule#name NewRelicTagRule#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The value of the tag.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/new_relic_tag_rule#value NewRelicTagRule#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

