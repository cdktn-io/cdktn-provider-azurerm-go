// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package routemap


type RouteMapRuleActionParameter struct {
	// A list of AS paths.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/route_map#as_path RouteMap#as_path}
	AsPath *[]*string `field:"optional" json:"asPath" yaml:"asPath"`
	// A list of BGP communities.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/route_map#community RouteMap#community}
	Community *[]*string `field:"optional" json:"community" yaml:"community"`
	// A list of route prefixes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/route_map#route_prefix RouteMap#route_prefix}
	RoutePrefix *[]*string `field:"optional" json:"routePrefix" yaml:"routePrefix"`
}

