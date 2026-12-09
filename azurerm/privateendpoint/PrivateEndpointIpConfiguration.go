// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package privateendpoint


type PrivateEndpointIpConfiguration struct {
	// The Name of the IP Configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_endpoint#name PrivateEndpoint#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The static IP address within the Private Endpoint's subnet to be used.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_endpoint#private_ip_address PrivateEndpoint#private_ip_address}
	PrivateIpAddress *string `field:"required" json:"privateIpAddress" yaml:"privateIpAddress"`
	// The member name this IP address applies to.
	//
	// If it is not specified, it will use the value of `subresource_name`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_endpoint#member_name PrivateEndpoint#member_name}
	MemberName *string `field:"optional" json:"memberName" yaml:"memberName"`
	// The subresource this IP address applies to. `subresource_names` corresponds to `group_id`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_endpoint#subresource_name PrivateEndpoint#subresource_name}
	SubresourceName *string `field:"optional" json:"subresourceName" yaml:"subresourceName"`
}

