// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationgateway


type ApplicationGatewayRewriteRuleSetRewriteRuleResponseHeaderConfiguration struct {
	// Header name of the header configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#header_name ApplicationGateway#header_name}
	HeaderName *string `field:"required" json:"headerName" yaml:"headerName"`
	// Header value of the header configuration. To delete a response header set this property to an empty string.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#header_value ApplicationGateway#header_value}
	HeaderValue *string `field:"required" json:"headerValue" yaml:"headerValue"`
}

