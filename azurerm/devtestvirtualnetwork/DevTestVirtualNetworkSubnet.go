// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package devtestvirtualnetwork


type DevTestVirtualNetworkSubnet struct {
	// shared_public_ip_address block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_virtual_network#shared_public_ip_address DevTestVirtualNetwork#shared_public_ip_address}
	SharedPublicIpAddress *DevTestVirtualNetworkSubnetSharedPublicIpAddress `field:"optional" json:"sharedPublicIpAddress" yaml:"sharedPublicIpAddress"`
	// Whether this subnet can be used for creating Virtual Machines.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_virtual_network#use_in_virtual_machine_creation DevTestVirtualNetwork#use_in_virtual_machine_creation}
	UseInVirtualMachineCreation *string `field:"optional" json:"useInVirtualMachineCreation" yaml:"useInVirtualMachineCreation"`
	// Whether Virtual Machines in this Subnet can use Public IP Addresses.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_virtual_network#use_public_ip_address DevTestVirtualNetwork#use_public_ip_address}
	UsePublicIpAddress *string `field:"optional" json:"usePublicIpAddress" yaml:"usePublicIpAddress"`
}

