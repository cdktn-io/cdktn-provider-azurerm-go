// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package firewall


type FirewallManagementIpConfiguration struct {
	// The name of the IP Configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall#name Firewall#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The ID of the Public IP Address associated with the firewall.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall#public_ip_address_id Firewall#public_ip_address_id}
	PublicIpAddressId *string `field:"required" json:"publicIpAddressId" yaml:"publicIpAddressId"`
	// Reference to the subnet associated with the IP Configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall#subnet_id Firewall#subnet_id}
	SubnetId *string `field:"required" json:"subnetId" yaml:"subnetId"`
}

