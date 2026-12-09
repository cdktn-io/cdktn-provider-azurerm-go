// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package webapplicationfirewallpolicy


type WebApplicationFirewallPolicyManagedRulesManagedRuleSet struct {
	// The rule set version.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#version WebApplicationFirewallPolicy#version}
	Version *string `field:"required" json:"version" yaml:"version"`
	// rule_group_override block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#rule_group_override WebApplicationFirewallPolicy#rule_group_override}
	RuleGroupOverride interface{} `field:"optional" json:"ruleGroupOverride" yaml:"ruleGroupOverride"`
	// The rule set type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#type WebApplicationFirewallPolicy#type}
	Type *string `field:"optional" json:"type" yaml:"type"`
}

