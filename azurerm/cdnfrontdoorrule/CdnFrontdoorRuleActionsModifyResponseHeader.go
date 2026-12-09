// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cdnfrontdoorrule


type CdnFrontdoorRuleActionsModifyResponseHeader struct {
	// The name of the header to modify.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#header_name CdnFrontdoorRule#header_name}
	HeaderName *string `field:"required" json:"headerName" yaml:"headerName"`
	// The action to take on `header_name`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#operator CdnFrontdoorRule#operator}
	Operator *string `field:"required" json:"operator" yaml:"operator"`
	// The value to append or overwrite.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#header_value CdnFrontdoorRule#header_value}
	HeaderValue *string `field:"optional" json:"headerValue" yaml:"headerValue"`
}

