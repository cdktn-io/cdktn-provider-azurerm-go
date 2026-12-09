// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualnetworkgatewaynatrule


type VirtualNetworkGatewayNatRuleExternalMapping struct {
	// The string CIDR representing the address space for the Virtual Network Gateway NAT Rule external mapping.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway_nat_rule#address_space VirtualNetworkGatewayNatRule#address_space}
	AddressSpace *string `field:"required" json:"addressSpace" yaml:"addressSpace"`
	// The single port range for the Virtual Network Gateway NAT Rule external mapping.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway_nat_rule#port_range VirtualNetworkGatewayNatRule#port_range}
	PortRange *string `field:"optional" json:"portRange" yaml:"portRange"`
}

