// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualnetworkgateway


type VirtualNetworkGatewayPolicyGroupPolicyMember struct {
	// The name of the Virtual Network Gateway Policy Group Member.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#name VirtualNetworkGateway#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The VPN Policy Member attribute type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#type VirtualNetworkGateway#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The value of attribute that is used for this Virtual Network Gateway Policy Group Member.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#value VirtualNetworkGateway#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

