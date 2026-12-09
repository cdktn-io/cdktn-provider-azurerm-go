// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lb


type LbFrontendIpConfiguration struct {
	// The name of the frontend IP configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb#name Lb#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The Frontend IP Configuration ID of a Gateway SKU Load Balancer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb#gateway_load_balancer_frontend_ip_configuration_id Lb#gateway_load_balancer_frontend_ip_configuration_id}
	GatewayLoadBalancerFrontendIpConfigurationId *string `field:"optional" json:"gatewayLoadBalancerFrontendIpConfigurationId" yaml:"gatewayLoadBalancerFrontendIpConfigurationId"`
	// Private IP Address to assign to the Load Balancer.
	//
	// The last one and first four IPs in any range are reserved and cannot be manually assigned.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb#private_ip_address Lb#private_ip_address}
	PrivateIpAddress *string `field:"optional" json:"privateIpAddress" yaml:"privateIpAddress"`
	// The allocation method for the Private IP Address used by this Load Balancer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb#private_ip_address_allocation Lb#private_ip_address_allocation}
	PrivateIpAddressAllocation *string `field:"optional" json:"privateIpAddressAllocation" yaml:"privateIpAddressAllocation"`
	// The version of IP that the Private IP Address is.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb#private_ip_address_version Lb#private_ip_address_version}
	PrivateIpAddressVersion *string `field:"optional" json:"privateIpAddressVersion" yaml:"privateIpAddressVersion"`
	// The ID of a Public IP Address which should be associated with the Load Balancer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb#public_ip_address_id Lb#public_ip_address_id}
	PublicIpAddressId *string `field:"optional" json:"publicIpAddressId" yaml:"publicIpAddressId"`
	// The ID of a Public IP Prefix which should be associated with the Load Balancer.
	//
	// Public IP Prefix can only be used with outbound rules.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb#public_ip_prefix_id Lb#public_ip_prefix_id}
	PublicIpPrefixId *string `field:"optional" json:"publicIpPrefixId" yaml:"publicIpPrefixId"`
	// The ID of the Subnet which should be associated with the IP Configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb#subnet_id Lb#subnet_id}
	SubnetId *string `field:"optional" json:"subnetId" yaml:"subnetId"`
	// A set of availability zones to deploy to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb#zones Lb#zones}
	Zones *[]*string `field:"optional" json:"zones" yaml:"zones"`
}

