// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualhubroutetable


type VirtualHubRouteTableRoute struct {
	// A list of destination addresses for this route.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub_route_table#destinations VirtualHubRouteTable#destinations}
	Destinations *[]*string `field:"required" json:"destinations" yaml:"destinations"`
	// The type of destinations.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub_route_table#destinations_type VirtualHubRouteTable#destinations_type}
	DestinationsType *string `field:"required" json:"destinationsType" yaml:"destinationsType"`
	// The name which should be used for this route.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub_route_table#name VirtualHubRouteTable#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The next hop's resource ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub_route_table#next_hop VirtualHubRouteTable#next_hop}
	NextHop *string `field:"required" json:"nextHop" yaml:"nextHop"`
	// The type of next hop.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub_route_table#next_hop_type VirtualHubRouteTable#next_hop_type}
	NextHopType *string `field:"optional" json:"nextHopType" yaml:"nextHopType"`
}

