// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package iothubdps


type IothubDpsIpFilterRule struct {
	// The desired action for requests captured by this rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_dps#action IothubDps#action}
	Action *string `field:"required" json:"action" yaml:"action"`
	// The IP address range in CIDR notation for the rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_dps#ip_mask IothubDps#ip_mask}
	IpMask *string `field:"required" json:"ipMask" yaml:"ipMask"`
	// The name of the filter.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_dps#name IothubDps#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Target for requests captured by this rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_dps#target IothubDps#target}
	Target *string `field:"optional" json:"target" yaml:"target"`
}

