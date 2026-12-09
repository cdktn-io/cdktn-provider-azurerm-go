// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package webapplicationfirewallpolicy


type WebApplicationFirewallPolicyCustomRules struct {
	// Type of action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#action WebApplicationFirewallPolicy#action}
	Action *string `field:"required" json:"action" yaml:"action"`
	// match_conditions block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#match_conditions WebApplicationFirewallPolicy#match_conditions}
	MatchConditions interface{} `field:"required" json:"matchConditions" yaml:"matchConditions"`
	// Describes priority of the rule. Rules with a lower value will be evaluated before rules with a higher value.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#priority WebApplicationFirewallPolicy#priority}
	Priority *float64 `field:"required" json:"priority" yaml:"priority"`
	// Describes the type of rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#rule_type WebApplicationFirewallPolicy#rule_type}
	RuleType *string `field:"required" json:"ruleType" yaml:"ruleType"`
	// Describes if the policy is in enabled state or disabled state.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#enabled WebApplicationFirewallPolicy#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// What grouping the rate limit will count requests by.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#group_rate_limit_by WebApplicationFirewallPolicy#group_rate_limit_by}
	GroupRateLimitBy *string `field:"optional" json:"groupRateLimitBy" yaml:"groupRateLimitBy"`
	// The name of the resource that is unique within a policy.
	//
	// This name can be used to access the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#name WebApplicationFirewallPolicy#name}
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The duration at which the rate limit policy will be applied.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#rate_limit_duration WebApplicationFirewallPolicy#rate_limit_duration}
	RateLimitDuration *string `field:"optional" json:"rateLimitDuration" yaml:"rateLimitDuration"`
	// The threshold value for the rate limit policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#rate_limit_threshold WebApplicationFirewallPolicy#rate_limit_threshold}
	RateLimitThreshold *float64 `field:"optional" json:"rateLimitThreshold" yaml:"rateLimitThreshold"`
}

