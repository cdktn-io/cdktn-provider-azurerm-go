// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package networkprofile


type NetworkProfileContainerNetworkInterfaceIpConfiguration struct {
	// The name of the IP Configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_profile#name NetworkProfile#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Reference to the subnet associated with the IP Configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_profile#subnet_id NetworkProfile#subnet_id}
	SubnetId *string `field:"required" json:"subnetId" yaml:"subnetId"`
}

