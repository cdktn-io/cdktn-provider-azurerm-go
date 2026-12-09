// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualhubconnection


type VirtualHubConnectionRoutingPropagatedRouteTable struct {
	// The list of labels to assign to this Route Table.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub_connection#labels VirtualHubConnection#labels}
	Labels *[]*string `field:"optional" json:"labels" yaml:"labels"`
	// A list of Route Table IDs to be associated with this Virtual Hub Connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub_connection#route_table_ids VirtualHubConnection#route_table_ids}
	RouteTableIds *[]*string `field:"optional" json:"routeTableIds" yaml:"routeTableIds"`
}

