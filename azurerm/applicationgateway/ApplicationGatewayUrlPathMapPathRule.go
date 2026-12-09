// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationgateway


type ApplicationGatewayUrlPathMapPathRule struct {
	// The Name of the Path Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#name ApplicationGateway#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// A list of Paths used in this Path Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#paths ApplicationGateway#paths}
	Paths *[]*string `field:"required" json:"paths" yaml:"paths"`
	// The Name of the Backend Address Pool to use for this Path Rule.
	//
	// Cannot be set if `redirect_configuration_name` is set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#backend_address_pool_name ApplicationGateway#backend_address_pool_name}
	BackendAddressPoolName *string `field:"optional" json:"backendAddressPoolName" yaml:"backendAddressPoolName"`
	// The Name of the Backend HTTP Settings Collection to use for this Path Rule.
	//
	// Cannot be set if `redirect_configuration_name` is set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#backend_http_settings_name ApplicationGateway#backend_http_settings_name}
	BackendHttpSettingsName *string `field:"optional" json:"backendHttpSettingsName" yaml:"backendHttpSettingsName"`
	// The ID of the Web Application Firewall Policy which should be used as an HTTP Listener.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#firewall_policy_id ApplicationGateway#firewall_policy_id}
	FirewallPolicyId *string `field:"optional" json:"firewallPolicyId" yaml:"firewallPolicyId"`
	// The Name of a Redirect Configuration to use for this Path Rule.
	//
	// Cannot be set if `backend_address_pool_name` or `backend_http_settings_name` is set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#redirect_configuration_name ApplicationGateway#redirect_configuration_name}
	RedirectConfigurationName *string `field:"optional" json:"redirectConfigurationName" yaml:"redirectConfigurationName"`
	// The Name of the Rewrite Rule Set which should be used for this URL Path Map.
	//
	// Only valid for v2 SKUs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#rewrite_rule_set_name ApplicationGateway#rewrite_rule_set_name}
	RewriteRuleSetName *string `field:"optional" json:"rewriteRuleSetName" yaml:"rewriteRuleSetName"`
}

