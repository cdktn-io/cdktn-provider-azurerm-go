// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cdnfrontdoorrule


type CdnFrontdoorRuleActionsRouteConfigurationOverrideCaching struct {
	// Controls how Front Door handles cache behaviour for the response.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#behaviour CdnFrontdoorRule#behaviour}
	Behaviour *string `field:"required" json:"behaviour" yaml:"behaviour"`
	// Whether compression is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#compression_enabled CdnFrontdoorRule#compression_enabled}
	CompressionEnabled interface{} `field:"optional" json:"compressionEnabled" yaml:"compressionEnabled"`
	// When `behaviour` is set to `OverrideAlways` or `OverrideIfOriginMissing`, this field specifies the cache duration to use and is required.
	//
	// The maximum. If the desired maximum cache duration is less than `1` day, specify it in the `HH:MM:SS` format, for example `23:59:59`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#duration CdnFrontdoorRule#duration}
	Duration *string `field:"optional" json:"duration" yaml:"duration"`
	// Controls how query strings contribute to the cache key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#query_string_behaviour CdnFrontdoorRule#query_string_behaviour}
	QueryStringBehaviour *string `field:"optional" json:"queryStringBehaviour" yaml:"queryStringBehaviour"`
	// A list of query string parameter names. A maximum of `100` parameters may be defined.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#query_string_parameters CdnFrontdoorRule#query_string_parameters}
	QueryStringParameters *[]*string `field:"optional" json:"queryStringParameters" yaml:"queryStringParameters"`
}

