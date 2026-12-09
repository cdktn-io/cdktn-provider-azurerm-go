// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package privateendpoint


type PrivateEndpointPrivateDnsZoneGroup struct {
	// The Name of the Private DNS Zone Group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_endpoint#name PrivateEndpoint#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The list of Private DNS Zones to include within the `private_dns_zone_group`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_endpoint#private_dns_zone_ids PrivateEndpoint#private_dns_zone_ids}
	PrivateDnsZoneIds *[]*string `field:"required" json:"privateDnsZoneIds" yaml:"privateDnsZoneIds"`
}

