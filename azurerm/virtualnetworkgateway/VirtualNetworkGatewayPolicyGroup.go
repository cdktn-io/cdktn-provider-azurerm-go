// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualnetworkgateway


type VirtualNetworkGatewayPolicyGroup struct {
	// The name of the Virtual Network Gateway Policy Group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#name VirtualNetworkGateway#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// policy_member block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#policy_member VirtualNetworkGateway#policy_member}
	PolicyMember interface{} `field:"required" json:"policyMember" yaml:"policyMember"`
	// Whether this is a Default Virtual Network Gateway Policy Group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#is_default VirtualNetworkGateway#is_default}
	IsDefault interface{} `field:"optional" json:"isDefault" yaml:"isDefault"`
	// The priority for the Virtual Network Gateway Policy Group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#priority VirtualNetworkGateway#priority}
	Priority *float64 `field:"optional" json:"priority" yaml:"priority"`
}

