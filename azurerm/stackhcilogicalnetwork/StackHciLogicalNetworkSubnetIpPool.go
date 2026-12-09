// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package stackhcilogicalnetwork


type StackHciLogicalNetworkSubnetIpPool struct {
	// The IPv4 address of the end of the IP address pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_logical_network#end StackHciLogicalNetwork#end}
	End *string `field:"required" json:"end" yaml:"end"`
	// The IPv4 address of the start of the IP address pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_logical_network#start StackHciLogicalNetwork#start}
	Start *string `field:"required" json:"start" yaml:"start"`
}

