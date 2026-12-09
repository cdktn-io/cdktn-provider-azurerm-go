// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadogmonitor


type DatadogMonitorDatadogOrganization struct {
	// API key associated to the Datadog organization.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/datadog_monitor#api_key DatadogMonitor#api_key}
	ApiKey *string `field:"required" json:"apiKey" yaml:"apiKey"`
	// Application key associated to the Datadog organization.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/datadog_monitor#application_key DatadogMonitor#application_key}
	ApplicationKey *string `field:"required" json:"applicationKey" yaml:"applicationKey"`
	// The ID of the enterprise_app.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/datadog_monitor#enterprise_app_id DatadogMonitor#enterprise_app_id}
	EnterpriseAppId *string `field:"optional" json:"enterpriseAppId" yaml:"enterpriseAppId"`
	// The auth code used to linking to an existing Datadog organization.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/datadog_monitor#linking_auth_code DatadogMonitor#linking_auth_code}
	LinkingAuthCode *string `field:"optional" json:"linkingAuthCode" yaml:"linkingAuthCode"`
	// The ID of the linking_client.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/datadog_monitor#linking_client_id DatadogMonitor#linking_client_id}
	LinkingClientId *string `field:"optional" json:"linkingClientId" yaml:"linkingClientId"`
	// The redirect URI for linking.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/datadog_monitor#redirect_uri DatadogMonitor#redirect_uri}
	RedirectUri *string `field:"optional" json:"redirectUri" yaml:"redirectUri"`
}

