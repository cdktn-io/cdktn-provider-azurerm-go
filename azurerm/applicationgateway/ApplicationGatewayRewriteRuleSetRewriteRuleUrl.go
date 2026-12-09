// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationgateway


type ApplicationGatewayRewriteRuleSetRewriteRuleUrl struct {
	// The components used to rewrite the URL.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#components ApplicationGateway#components}
	Components *string `field:"optional" json:"components" yaml:"components"`
	// The URL path to rewrite.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#path ApplicationGateway#path}
	Path *string `field:"optional" json:"path" yaml:"path"`
	// The query string to rewrite.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#query_string ApplicationGateway#query_string}
	QueryString *string `field:"optional" json:"queryString" yaml:"queryString"`
	// Whether the URL path map should be reevaluated after this rewrite has been applied. [More info on rewrite configuration](https://learn.microsoft.com/azure/application-gateway/rewrite-http-headers-url#rewrite-configuration).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#reroute ApplicationGateway#reroute}
	Reroute interface{} `field:"optional" json:"reroute" yaml:"reroute"`
}

