// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package webapplicationfirewallpolicy


type WebApplicationFirewallPolicyCustomRulesMatchConditions struct {
	// match_variables block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#match_variables WebApplicationFirewallPolicy#match_variables}
	MatchVariables interface{} `field:"required" json:"matchVariables" yaml:"matchVariables"`
	// Describes operator to be matched.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#operator WebApplicationFirewallPolicy#operator}
	Operator *string `field:"required" json:"operator" yaml:"operator"`
	// A list of match values. This is **Required** when the `operator` is not `Any`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#match_values WebApplicationFirewallPolicy#match_values}
	MatchValues *[]*string `field:"optional" json:"matchValues" yaml:"matchValues"`
	// Describes if this is negate condition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#negation_condition WebApplicationFirewallPolicy#negation_condition}
	NegationCondition interface{} `field:"optional" json:"negationCondition" yaml:"negationCondition"`
	// A list of transformations to do before the match is attempted.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#transforms WebApplicationFirewallPolicy#transforms}
	Transforms *[]*string `field:"optional" json:"transforms" yaml:"transforms"`
}

