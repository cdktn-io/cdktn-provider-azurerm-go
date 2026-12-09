// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package routemap


type RouteMapRuleMatchCriterion struct {
	// The match condition to apply the rule of the Route Map.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/route_map#match_condition RouteMap#match_condition}
	MatchCondition *string `field:"required" json:"matchCondition" yaml:"matchCondition"`
	// A list of AS paths which this criterion matches.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/route_map#as_path RouteMap#as_path}
	AsPath *[]*string `field:"optional" json:"asPath" yaml:"asPath"`
	// A list of BGP communities which this criterion matches.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/route_map#community RouteMap#community}
	Community *[]*string `field:"optional" json:"community" yaml:"community"`
	// A list of route prefixes which this criterion matches.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/route_map#route_prefix RouteMap#route_prefix}
	RoutePrefix *[]*string `field:"optional" json:"routePrefix" yaml:"routePrefix"`
}

