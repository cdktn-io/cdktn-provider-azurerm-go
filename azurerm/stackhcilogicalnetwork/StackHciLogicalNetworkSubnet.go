// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package stackhcilogicalnetwork


type StackHciLogicalNetworkSubnet struct {
	// The IP address allocation method for the subnet.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_logical_network#ip_allocation_method StackHciLogicalNetwork#ip_allocation_method}
	IpAllocationMethod *string `field:"required" json:"ipAllocationMethod" yaml:"ipAllocationMethod"`
	// The address prefix in CIDR notation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_logical_network#address_prefix StackHciLogicalNetwork#address_prefix}
	AddressPrefix *string `field:"optional" json:"addressPrefix" yaml:"addressPrefix"`
	// ip_pool block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_logical_network#ip_pool StackHciLogicalNetwork#ip_pool}
	IpPool interface{} `field:"optional" json:"ipPool" yaml:"ipPool"`
	// route block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_logical_network#route StackHciLogicalNetwork#route}
	Route *StackHciLogicalNetworkSubnetRoute `field:"optional" json:"route" yaml:"route"`
	// The VLAN ID for the Logical Network.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_logical_network#vlan_id StackHciLogicalNetwork#vlan_id}
	VlanId *float64 `field:"optional" json:"vlanId" yaml:"vlanId"`
}

