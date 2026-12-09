// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cdnendpoint


type CdnEndpointGlobalDeliveryRuleUrlRedirectAction struct {
	// Type of the redirect.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#redirect_type CdnEndpoint#redirect_type}
	RedirectType *string `field:"required" json:"redirectType" yaml:"redirectType"`
	// The fragment part of the URL. This value must not start with a `#`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#fragment CdnEndpoint#fragment}
	Fragment *string `field:"optional" json:"fragment" yaml:"fragment"`
	// The hostname part of the URL.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#hostname CdnEndpoint#hostname}
	Hostname *string `field:"optional" json:"hostname" yaml:"hostname"`
	// The path part of the URL. This value must begin with a `/`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#path CdnEndpoint#path}
	Path *string `field:"optional" json:"path" yaml:"path"`
	// The protocol part of the URL.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#protocol CdnEndpoint#protocol}
	Protocol *string `field:"optional" json:"protocol" yaml:"protocol"`
	// The query string part of the URL.
	//
	// This value must not start with a `?` or `&` and must be in `<key>=<value>` format separated by `&`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#query_string CdnEndpoint#query_string}
	QueryString *string `field:"optional" json:"queryString" yaml:"queryString"`
}

