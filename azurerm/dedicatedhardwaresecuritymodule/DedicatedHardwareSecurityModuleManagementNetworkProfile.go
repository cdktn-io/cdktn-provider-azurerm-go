// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dedicatedhardwaresecuritymodule


type DedicatedHardwareSecurityModuleManagementNetworkProfile struct {
	// The private IPv4 address of the network interface.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dedicated_hardware_security_module#network_interface_private_ip_addresses DedicatedHardwareSecurityModule#network_interface_private_ip_addresses}
	NetworkInterfacePrivateIpAddresses *[]*string `field:"required" json:"networkInterfacePrivateIpAddresses" yaml:"networkInterfacePrivateIpAddresses"`
	// The ID of the subnet.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dedicated_hardware_security_module#subnet_id DedicatedHardwareSecurityModule#subnet_id}
	SubnetId *string `field:"required" json:"subnetId" yaml:"subnetId"`
}

