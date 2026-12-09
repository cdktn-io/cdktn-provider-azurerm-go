// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationgateway


type ApplicationGatewayFrontendIpConfiguration struct {
	// The name of the Frontend IP Configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#name ApplicationGateway#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The Private IP Address to use for the Application Gateway.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#private_ip_address ApplicationGateway#private_ip_address}
	PrivateIpAddress *string `field:"optional" json:"privateIpAddress" yaml:"privateIpAddress"`
	// The Allocation Method for the Private IP Address.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#private_ip_address_allocation ApplicationGateway#private_ip_address_allocation}
	PrivateIpAddressAllocation *string `field:"optional" json:"privateIpAddressAllocation" yaml:"privateIpAddressAllocation"`
	// The name of the Private Link configuration to use for this frontend IP configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#private_link_configuration_name ApplicationGateway#private_link_configuration_name}
	PrivateLinkConfigurationName *string `field:"optional" json:"privateLinkConfigurationName" yaml:"privateLinkConfigurationName"`
	// The ID of a Public IP Address which the Application Gateway should use.
	//
	// The allocation method for the Public IP Address depends on the `sku` of this Application Gateway. Refer to the [Azure documentation for public IP addresses](https://learn.microsoft.com/azure/virtual-network/public-ip-addresses#application-gateways) for details.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#public_ip_address_id ApplicationGateway#public_ip_address_id}
	PublicIpAddressId *string `field:"optional" json:"publicIpAddressId" yaml:"publicIpAddressId"`
	// The ID of the Subnet.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#subnet_id ApplicationGateway#subnet_id}
	SubnetId *string `field:"optional" json:"subnetId" yaml:"subnetId"`
}

