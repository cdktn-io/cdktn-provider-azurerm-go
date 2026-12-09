// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package stackhcilogicalnetwork


type StackHciLogicalNetworkSubnetRoute struct {
	// The Address in CIDR notation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_logical_network#address_prefix StackHciLogicalNetwork#address_prefix}
	AddressPrefix *string `field:"required" json:"addressPrefix" yaml:"addressPrefix"`
	// The IPv4 address of the next hop.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_logical_network#next_hop_ip_address StackHciLogicalNetwork#next_hop_ip_address}
	NextHopIpAddress *string `field:"required" json:"nextHopIpAddress" yaml:"nextHopIpAddress"`
	// The name of the route.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_logical_network#name StackHciLogicalNetwork#name}
	Name *string `field:"optional" json:"name" yaml:"name"`
}

