// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationgateway


type ApplicationGatewayRedirectConfiguration struct {
	// Unique name of the redirect configuration block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#name ApplicationGateway#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The type of redirect.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#redirect_type ApplicationGateway#redirect_type}
	RedirectType *string `field:"required" json:"redirectType" yaml:"redirectType"`
	// Whether to include the path in the redirected URL.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#include_path ApplicationGateway#include_path}
	IncludePath interface{} `field:"optional" json:"includePath" yaml:"includePath"`
	// Whether to include the query string in the redirected URL.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#include_query_string ApplicationGateway#include_query_string}
	IncludeQueryString interface{} `field:"optional" json:"includeQueryString" yaml:"includeQueryString"`
	// The name of the listener to redirect to. Cannot be set if `target_url` is set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#target_listener_name ApplicationGateway#target_listener_name}
	TargetListenerName *string `field:"optional" json:"targetListenerName" yaml:"targetListenerName"`
	// The URL to redirect the request to. Cannot be set if `target_listener_name` is set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#target_url ApplicationGateway#target_url}
	TargetUrl *string `field:"optional" json:"targetUrl" yaml:"targetUrl"`
}

