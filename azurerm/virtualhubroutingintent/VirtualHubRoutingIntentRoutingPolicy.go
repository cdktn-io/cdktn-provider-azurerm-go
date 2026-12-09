// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualhubroutingintent


type VirtualHubRoutingIntentRoutingPolicy struct {
	// A list of destinations which this routing policy is applicable to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub_routing_intent#destinations VirtualHubRoutingIntent#destinations}
	Destinations *[]*string `field:"required" json:"destinations" yaml:"destinations"`
	// The unique name for the routing policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub_routing_intent#name VirtualHubRoutingIntent#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The resource ID of the next hop on which this routing policy is applicable to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub_routing_intent#next_hop VirtualHubRoutingIntent#next_hop}
	NextHop *string `field:"required" json:"nextHop" yaml:"nextHop"`
}

