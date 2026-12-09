// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cdnfrontdoorrule


type CdnFrontdoorRuleActionsUrlRedirect struct {
	// The response type to return to the requestor.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#redirect_type CdnFrontdoorRule#redirect_type}
	RedirectType *string `field:"required" json:"redirectType" yaml:"redirectType"`
	// The fragment to use in the redirect. Leave this unset to preserve the incoming fragment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#destination_fragment CdnFrontdoorRule#destination_fragment}
	DestinationFragment *string `field:"optional" json:"destinationFragment" yaml:"destinationFragment"`
	// The host name you want the request to be redirected to. Leave this unset to preserve the incoming host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#destination_host_name CdnFrontdoorRule#destination_host_name}
	DestinationHostName *string `field:"optional" json:"destinationHostName" yaml:"destinationHostName"`
	// The path to use in the redirect. Leave this unset to preserve the incoming path.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#destination_path CdnFrontdoorRule#destination_path}
	DestinationPath *string `field:"optional" json:"destinationPath" yaml:"destinationPath"`
	// The query string used in the redirect URL.
	//
	// Leave this unset to preserve the incoming query string. The maximum allowed length for this field is `2048` characters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#query_string CdnFrontdoorRule#query_string}
	QueryString *string `field:"optional" json:"queryString" yaml:"queryString"`
	// The protocol the request is redirected as.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#redirect_protocol CdnFrontdoorRule#redirect_protocol}
	RedirectProtocol *string `field:"optional" json:"redirectProtocol" yaml:"redirectProtocol"`
}

