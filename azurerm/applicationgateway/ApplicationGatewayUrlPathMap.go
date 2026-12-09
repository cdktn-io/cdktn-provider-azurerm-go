// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationgateway


type ApplicationGatewayUrlPathMap struct {
	// The Name of the URL Path Map.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#name ApplicationGateway#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// path_rule block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#path_rule ApplicationGateway#path_rule}
	PathRule interface{} `field:"required" json:"pathRule" yaml:"pathRule"`
	// The Name of the Default Backend Address Pool which should be used for this URL Path Map.
	//
	// Cannot be set if `default_redirect_configuration_name` is set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#default_backend_address_pool_name ApplicationGateway#default_backend_address_pool_name}
	DefaultBackendAddressPoolName *string `field:"optional" json:"defaultBackendAddressPoolName" yaml:"defaultBackendAddressPoolName"`
	// The Name of the Default Backend HTTP Settings Collection which should be used for this URL Path Map.
	//
	// Cannot be set if `default_redirect_configuration_name` is set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#default_backend_http_settings_name ApplicationGateway#default_backend_http_settings_name}
	DefaultBackendHttpSettingsName *string `field:"optional" json:"defaultBackendHttpSettingsName" yaml:"defaultBackendHttpSettingsName"`
	// The Name of the Default Redirect Configuration which should be used for this URL Path Map.
	//
	// Cannot be set if either `default_backend_address_pool_name` or `default_backend_http_settings_name` is set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#default_redirect_configuration_name ApplicationGateway#default_redirect_configuration_name}
	DefaultRedirectConfigurationName *string `field:"optional" json:"defaultRedirectConfigurationName" yaml:"defaultRedirectConfigurationName"`
	// The Name of the Default Rewrite Rule Set which should be used for this URL Path Map.
	//
	// Only valid for v2 SKUs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#default_rewrite_rule_set_name ApplicationGateway#default_rewrite_rule_set_name}
	DefaultRewriteRuleSetName *string `field:"optional" json:"defaultRewriteRuleSetName" yaml:"defaultRewriteRuleSetName"`
}

