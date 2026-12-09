// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualnetworkgateway


type VirtualNetworkGatewayVpnClientConfigurationVirtualNetworkGatewayClientConnection struct {
	// A list of address prefixes for P2S VPN Client.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#address_prefixes VirtualNetworkGateway#address_prefixes}
	AddressPrefixes *[]*string `field:"required" json:"addressPrefixes" yaml:"addressPrefixes"`
	// The name of the Virtual Network Gateway Client Connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#name VirtualNetworkGateway#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// A list of names of Virtual Network Gateway Policy Groups.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#policy_group_names VirtualNetworkGateway#policy_group_names}
	PolicyGroupNames *[]*string `field:"required" json:"policyGroupNames" yaml:"policyGroupNames"`
}

