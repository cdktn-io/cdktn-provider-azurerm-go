// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cdnfrontdoororigingroup


type CdnFrontdoorOriginGroupHealthProbe struct {
	// The number of seconds between health probes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin_group#interval_in_seconds CdnFrontdoorOriginGroup#interval_in_seconds}
	IntervalInSeconds *float64 `field:"required" json:"intervalInSeconds" yaml:"intervalInSeconds"`
	// The protocol to use for health probe.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin_group#protocol CdnFrontdoorOriginGroup#protocol}
	Protocol *string `field:"required" json:"protocol" yaml:"protocol"`
	// The path relative to the origin that is used to determine the health of the origin.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin_group#path CdnFrontdoorOriginGroup#path}
	Path *string `field:"optional" json:"path" yaml:"path"`
	// The type of health probe request that is made.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin_group#request_type CdnFrontdoorOriginGroup#request_type}
	RequestType *string `field:"optional" json:"requestType" yaml:"requestType"`
}

