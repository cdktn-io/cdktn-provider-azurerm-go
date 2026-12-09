// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationgateway


type ApplicationGatewayRequestRoutingRule struct {
	// The Name of the HTTP Listener which should be used for this Routing Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#http_listener_name ApplicationGateway#http_listener_name}
	HttpListenerName *string `field:"required" json:"httpListenerName" yaml:"httpListenerName"`
	// The Name of this Request Routing Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#name ApplicationGateway#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The Type of Routing that should be used for this Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#rule_type ApplicationGateway#rule_type}
	RuleType *string `field:"required" json:"ruleType" yaml:"ruleType"`
	// The Name of the Backend Address Pool which should be used for this Routing Rule.
	//
	// Cannot be set if `redirect_configuration_name` is set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#backend_address_pool_name ApplicationGateway#backend_address_pool_name}
	BackendAddressPoolName *string `field:"optional" json:"backendAddressPoolName" yaml:"backendAddressPoolName"`
	// The Name of the Backend HTTP Settings Collection which should be used for this Routing Rule.
	//
	// Cannot be set if `redirect_configuration_name` is set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#backend_http_settings_name ApplicationGateway#backend_http_settings_name}
	BackendHttpSettingsName *string `field:"optional" json:"backendHttpSettingsName" yaml:"backendHttpSettingsName"`
	// Rule evaluation order can be dictated by specifying an integer value from `1` to `20000` with `1` being the highest priority and `20000` being the lowest priority.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#priority ApplicationGateway#priority}
	Priority *float64 `field:"optional" json:"priority" yaml:"priority"`
	// The Name of the Redirect Configuration which should be used for this Routing Rule.
	//
	// Cannot be set if either `backend_address_pool_name` or `backend_http_settings_name` is set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#redirect_configuration_name ApplicationGateway#redirect_configuration_name}
	RedirectConfigurationName *string `field:"optional" json:"redirectConfigurationName" yaml:"redirectConfigurationName"`
	// The Name of the Rewrite Rule Set which should be used for this Routing Rule.
	//
	// Only valid for v2 SKUs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#rewrite_rule_set_name ApplicationGateway#rewrite_rule_set_name}
	RewriteRuleSetName *string `field:"optional" json:"rewriteRuleSetName" yaml:"rewriteRuleSetName"`
	// The Name of the URL Path Map which should be associated with this Routing Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#url_path_map_name ApplicationGateway#url_path_map_name}
	UrlPathMapName *string `field:"optional" json:"urlPathMapName" yaml:"urlPathMapName"`
}

