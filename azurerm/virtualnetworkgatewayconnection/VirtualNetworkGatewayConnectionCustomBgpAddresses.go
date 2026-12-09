// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualnetworkgatewayconnection


type VirtualNetworkGatewayConnectionCustomBgpAddresses struct {
	// Single IP address that is part of the `azurerm_virtual_network_gateway` ip_configuration (first one).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway_connection#primary VirtualNetworkGatewayConnection#primary}
	Primary *string `field:"required" json:"primary" yaml:"primary"`
	// Single IP address that is part of the `azurerm_virtual_network_gateway` ip_configuration (second one).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway_connection#secondary VirtualNetworkGatewayConnection#secondary}
	Secondary *string `field:"optional" json:"secondary" yaml:"secondary"`
}

