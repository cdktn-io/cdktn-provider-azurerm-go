// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package frontdoorfirewallpolicy


type FrontdoorFirewallPolicyCustomRuleMatchCondition struct {
	// Up to `600` possible values to match. Limit is in total across all `match_condition` blocks and `match_values` arguments.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_firewall_policy#match_values FrontdoorFirewallPolicy#match_values}
	MatchValues *[]*string `field:"required" json:"matchValues" yaml:"matchValues"`
	// The request variable to compare with.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_firewall_policy#match_variable FrontdoorFirewallPolicy#match_variable}
	MatchVariable *string `field:"required" json:"matchVariable" yaml:"matchVariable"`
	// Comparison type to use for matching with the variable value.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_firewall_policy#operator FrontdoorFirewallPolicy#operator}
	Operator *string `field:"required" json:"operator" yaml:"operator"`
	// Whether the result of the condition should be negated.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_firewall_policy#negation_condition FrontdoorFirewallPolicy#negation_condition}
	NegationCondition interface{} `field:"optional" json:"negationCondition" yaml:"negationCondition"`
	// Match against a specific key if the `match_variable` is `QueryString`, `PostArgs`, `RequestHeader` or `Cookies`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_firewall_policy#selector FrontdoorFirewallPolicy#selector}
	Selector *string `field:"optional" json:"selector" yaml:"selector"`
	// Up to `5` transforms to apply.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_firewall_policy#transforms FrontdoorFirewallPolicy#transforms}
	Transforms *[]*string `field:"optional" json:"transforms" yaml:"transforms"`
}

