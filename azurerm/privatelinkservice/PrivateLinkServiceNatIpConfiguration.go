// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package privatelinkservice


type PrivateLinkServiceNatIpConfiguration struct {
	// The name which should be used for the NAT IP Configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_link_service#name PrivateLinkService#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Whether this is the primary IP configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_link_service#primary PrivateLinkService#primary}
	Primary interface{} `field:"required" json:"primary" yaml:"primary"`
	// The ID of the Subnet which should be used for the Private Link Service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_link_service#subnet_id PrivateLinkService#subnet_id}
	SubnetId *string `field:"required" json:"subnetId" yaml:"subnetId"`
	// A Private Static IP Address for this IP Configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_link_service#private_ip_address PrivateLinkService#private_ip_address}
	PrivateIpAddress *string `field:"optional" json:"privateIpAddress" yaml:"privateIpAddress"`
	// The version of the IP Protocol which should be used. At this time the only.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_link_service#private_ip_address_version PrivateLinkService#private_ip_address_version}
	PrivateIpAddressVersion *string `field:"optional" json:"privateIpAddressVersion" yaml:"privateIpAddressVersion"`
}

