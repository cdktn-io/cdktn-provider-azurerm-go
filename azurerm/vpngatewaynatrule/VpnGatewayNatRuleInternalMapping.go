// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package vpngatewaynatrule


type VpnGatewayNatRuleInternalMapping struct {
	// The string CIDR representing the address space for the VPN Gateway NAT Rule internal mapping.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_gateway_nat_rule#address_space VpnGatewayNatRule#address_space}
	AddressSpace *string `field:"required" json:"addressSpace" yaml:"addressSpace"`
	// The single port range for the VPN Gateway NAT Rule internal mapping.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_gateway_nat_rule#port_range VpnGatewayNatRule#port_range}
	PortRange *string `field:"optional" json:"portRange" yaml:"portRange"`
}

