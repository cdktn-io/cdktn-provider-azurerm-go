// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package pointtositevpngateway


type PointToSiteVpnGatewayConnectionConfigurationRoutePropagatedRouteTable struct {
	// The list of Virtual Hub Route Table resource ID which the routes will be propagated to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/point_to_site_vpn_gateway#ids PointToSiteVpnGateway#ids}
	Ids *[]*string `field:"required" json:"ids" yaml:"ids"`
	// The list of labels to logically group Virtual Hub Route Tables which the routes will be propagated to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/point_to_site_vpn_gateway#labels PointToSiteVpnGateway#labels}
	Labels *[]*string `field:"optional" json:"labels" yaml:"labels"`
}

