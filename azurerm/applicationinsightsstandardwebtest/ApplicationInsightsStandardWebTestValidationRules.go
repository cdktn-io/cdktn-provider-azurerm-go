// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationinsightsstandardwebtest


type ApplicationInsightsStandardWebTestValidationRules struct {
	// content block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_standard_web_test#content ApplicationInsightsStandardWebTest#content}
	Content *ApplicationInsightsStandardWebTestValidationRulesContent `field:"optional" json:"content" yaml:"content"`
	// The expected status code of the response.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_standard_web_test#expected_status_code ApplicationInsightsStandardWebTest#expected_status_code}
	ExpectedStatusCode *float64 `field:"optional" json:"expectedStatusCode" yaml:"expectedStatusCode"`
	// Whether status code of the response should be ignored.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_standard_web_test#ignore_status_code ApplicationInsightsStandardWebTest#ignore_status_code}
	IgnoreStatusCode interface{} `field:"optional" json:"ignoreStatusCode" yaml:"ignoreStatusCode"`
	// The number of days of SSL certificate validity remaining for the checked endpoint.
	//
	// If the certificate has a shorter remaining lifetime left, the test will fail.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_standard_web_test#ssl_cert_remaining_lifetime ApplicationInsightsStandardWebTest#ssl_cert_remaining_lifetime}
	SslCertRemainingLifetime *float64 `field:"optional" json:"sslCertRemainingLifetime" yaml:"sslCertRemainingLifetime"`
	// Whether the SSL check should be enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_standard_web_test#ssl_check_enabled ApplicationInsightsStandardWebTest#ssl_check_enabled}
	SslCheckEnabled interface{} `field:"optional" json:"sslCheckEnabled" yaml:"sslCheckEnabled"`
}

