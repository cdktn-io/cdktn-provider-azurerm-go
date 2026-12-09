// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package healthcareservice


type HealthcareServiceAuthenticationConfiguration struct {
	// The intended audience to receive authentication tokens for the service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/healthcare_service#audience HealthcareService#audience}
	Audience *string `field:"optional" json:"audience" yaml:"audience"`
	// The Azure Active Directory (tenant) that serves as the authentication authority to access the service.
	//
	// Authority must be registered to Azure AD and in the following format: <https://{Azure-AD-endpoint}/{tenant-id}.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/healthcare_service#authority HealthcareService#authority}
	Authority *string `field:"optional" json:"authority" yaml:"authority"`
	// Enables the 'SMART on FHIR' option for mobile and web implementations.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/healthcare_service#smart_proxy_enabled HealthcareService#smart_proxy_enabled}
	SmartProxyEnabled interface{} `field:"optional" json:"smartProxyEnabled" yaml:"smartProxyEnabled"`
}

