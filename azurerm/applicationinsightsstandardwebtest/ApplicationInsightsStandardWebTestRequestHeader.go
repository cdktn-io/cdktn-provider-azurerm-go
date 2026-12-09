// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationinsightsstandardwebtest


type ApplicationInsightsStandardWebTestRequestHeader struct {
	// The name which should be used for a header in the request.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_standard_web_test#name ApplicationInsightsStandardWebTest#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The value which should be used for a header in the request.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_standard_web_test#value ApplicationInsightsStandardWebTest#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

