// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package frontdoor


type FrontdoorRoutingRuleRedirectConfiguration struct {
	// Protocol to use when redirecting.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor#redirect_protocol Frontdoor#redirect_protocol}
	RedirectProtocol *string `field:"required" json:"redirectProtocol" yaml:"redirectProtocol"`
	// Status code for the redirect.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor#redirect_type Frontdoor#redirect_type}
	RedirectType *string `field:"required" json:"redirectType" yaml:"redirectType"`
	// The destination fragment in the portion of URL after `#`.
	//
	// Set this to add a fragment to the redirect URL.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor#custom_fragment Frontdoor#custom_fragment}
	CustomFragment *string `field:"optional" json:"customFragment" yaml:"customFragment"`
	// Set this to change the URL for the redirection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor#custom_host Frontdoor#custom_host}
	CustomHost *string `field:"optional" json:"customHost" yaml:"customHost"`
	// The path to retain as per the incoming request, or update in the URL for the redirection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor#custom_path Frontdoor#custom_path}
	CustomPath *string `field:"optional" json:"customPath" yaml:"customPath"`
	// Replace any existing query string from the incoming request URL.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor#custom_query_string Frontdoor#custom_query_string}
	CustomQueryString *string `field:"optional" json:"customQueryString" yaml:"customQueryString"`
}

