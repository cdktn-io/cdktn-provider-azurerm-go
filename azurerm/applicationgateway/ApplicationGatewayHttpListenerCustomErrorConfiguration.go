// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationgateway


type ApplicationGatewayHttpListenerCustomErrorConfiguration struct {
	// Error page URL of the Application Gateway custom error.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#custom_error_page_url ApplicationGateway#custom_error_page_url}
	CustomErrorPageUrl *string `field:"required" json:"customErrorPageUrl" yaml:"customErrorPageUrl"`
	// Status code of the Application Gateway custom error.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#status_code ApplicationGateway#status_code}
	StatusCode *string `field:"required" json:"statusCode" yaml:"statusCode"`
}

