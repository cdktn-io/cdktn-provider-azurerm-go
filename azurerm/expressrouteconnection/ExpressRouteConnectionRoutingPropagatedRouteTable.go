// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package expressrouteconnection


type ExpressRouteConnectionRoutingPropagatedRouteTable struct {
	// The list of labels to logically group Route Tables.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_connection#labels ExpressRouteConnection#labels}
	Labels *[]*string `field:"optional" json:"labels" yaml:"labels"`
	// A list of IDs of the Virtual Hub Route Table to propagate routes from Express Route Connection to the Route Table.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_connection#route_table_ids ExpressRouteConnection#route_table_ids}
	RouteTableIds *[]*string `field:"optional" json:"routeTableIds" yaml:"routeTableIds"`
}

