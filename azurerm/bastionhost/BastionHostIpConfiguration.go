// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package bastionhost


type BastionHostIpConfiguration struct {
	// The name of the IP configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#name BastionHost#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Reference to a subnet in which this Bastion Host has been created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#subnet_id BastionHost#subnet_id}
	SubnetId *string `field:"required" json:"subnetId" yaml:"subnetId"`
	// Reference to a Public IP Address to associate with this Bastion Host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#public_ip_address_id BastionHost#public_ip_address_id}
	PublicIpAddressId *string `field:"optional" json:"publicIpAddressId" yaml:"publicIpAddressId"`
}

