// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package webapplicationfirewallpolicy


type WebApplicationFirewallPolicyCustomRulesMatchConditionsMatchVariables struct {
	// The name of the Match Variable.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#variable_name WebApplicationFirewallPolicy#variable_name}
	VariableName *string `field:"required" json:"variableName" yaml:"variableName"`
	// Describes field of the matchVariable collection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#selector WebApplicationFirewallPolicy#selector}
	Selector *string `field:"optional" json:"selector" yaml:"selector"`
}

