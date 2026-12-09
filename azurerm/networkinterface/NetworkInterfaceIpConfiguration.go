// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package networkinterface


type NetworkInterfaceIpConfiguration struct {
	// A name used for this IP Configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_interface#name NetworkInterface#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The allocation method used for the Private IP Address.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_interface#private_ip_address_allocation NetworkInterface#private_ip_address_allocation}
	PrivateIpAddressAllocation *string `field:"required" json:"privateIpAddressAllocation" yaml:"privateIpAddressAllocation"`
	// The Frontend IP Configuration ID of a Gateway SKU Load Balancer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_interface#gateway_load_balancer_frontend_ip_configuration_id NetworkInterface#gateway_load_balancer_frontend_ip_configuration_id}
	GatewayLoadBalancerFrontendIpConfigurationId *string `field:"optional" json:"gatewayLoadBalancerFrontendIpConfigurationId" yaml:"gatewayLoadBalancerFrontendIpConfigurationId"`
	// Whether this is the primary IP configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_interface#primary NetworkInterface#primary}
	Primary interface{} `field:"optional" json:"primary" yaml:"primary"`
	// The Static IP Address which should be used.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_interface#private_ip_address NetworkInterface#private_ip_address}
	PrivateIpAddress *string `field:"optional" json:"privateIpAddress" yaml:"privateIpAddress"`
	// The IP Version to use.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_interface#private_ip_address_version NetworkInterface#private_ip_address_version}
	PrivateIpAddressVersion *string `field:"optional" json:"privateIpAddressVersion" yaml:"privateIpAddressVersion"`
	// Reference to a Public IP Address to associate with this NIC.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_interface#public_ip_address_id NetworkInterface#public_ip_address_id}
	PublicIpAddressId *string `field:"optional" json:"publicIpAddressId" yaml:"publicIpAddressId"`
	// The ID of the Subnet where this Network Interface should be located in.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_interface#subnet_id NetworkInterface#subnet_id}
	SubnetId *string `field:"optional" json:"subnetId" yaml:"subnetId"`
}

