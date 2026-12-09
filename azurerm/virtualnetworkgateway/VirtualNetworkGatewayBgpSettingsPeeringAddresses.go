// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualnetworkgateway


type VirtualNetworkGatewayBgpSettingsPeeringAddresses struct {
	// A list of Azure custom APIPA addresses assigned to the BGP peer of the Virtual Network Gateway.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#apipa_addresses VirtualNetworkGateway#apipa_addresses}
	ApipaAddresses *[]*string `field:"optional" json:"apipaAddresses" yaml:"apipaAddresses"`
	// The name of the IP configuration of this Virtual Network Gateway.
	//
	// In case there are multiple `ip_configuration` blocks defined, this property is **required** to specify.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#ip_configuration_name VirtualNetworkGateway#ip_configuration_name}
	IpConfigurationName *string `field:"optional" json:"ipConfigurationName" yaml:"ipConfigurationName"`
}

