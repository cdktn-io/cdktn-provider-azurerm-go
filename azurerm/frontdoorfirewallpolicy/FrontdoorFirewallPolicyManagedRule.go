// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package frontdoorfirewallpolicy


type FrontdoorFirewallPolicyManagedRule struct {
	// The name of the managed rule to use with this resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_firewall_policy#type FrontdoorFirewallPolicy#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The version on the managed rule to use with this resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_firewall_policy#version FrontdoorFirewallPolicy#version}
	Version *string `field:"required" json:"version" yaml:"version"`
	// exclusion block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_firewall_policy#exclusion FrontdoorFirewallPolicy#exclusion}
	Exclusion interface{} `field:"optional" json:"exclusion" yaml:"exclusion"`
	// override block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_firewall_policy#override FrontdoorFirewallPolicy#override}
	Override interface{} `field:"optional" json:"override" yaml:"override"`
}

