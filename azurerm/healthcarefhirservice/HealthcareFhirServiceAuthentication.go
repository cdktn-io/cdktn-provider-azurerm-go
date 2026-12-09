// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package healthcarefhirservice


type HealthcareFhirServiceAuthentication struct {
	// The intended audience to receive authentication tokens for the service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/healthcare_fhir_service#audience HealthcareFhirService#audience}
	Audience *string `field:"required" json:"audience" yaml:"audience"`
	// The Azure Active Directory (tenant) that serves as the authentication authority to access the service.
	//
	// Authority must be registered to Azure AD and in the following format: <https://{Azure-AD-endpoint}/{tenant-id}.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/healthcare_fhir_service#authority HealthcareFhirService#authority}
	Authority *string `field:"required" json:"authority" yaml:"authority"`
	// Whether smart proxy is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/healthcare_fhir_service#smart_proxy_enabled HealthcareFhirService#smart_proxy_enabled}
	SmartProxyEnabled interface{} `field:"optional" json:"smartProxyEnabled" yaml:"smartProxyEnabled"`
}

