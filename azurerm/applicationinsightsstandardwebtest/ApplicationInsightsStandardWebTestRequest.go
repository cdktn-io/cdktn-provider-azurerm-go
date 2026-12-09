// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationinsightsstandardwebtest


type ApplicationInsightsStandardWebTestRequest struct {
	// The WebTest request URL.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_standard_web_test#url ApplicationInsightsStandardWebTest#url}
	Url *string `field:"required" json:"url" yaml:"url"`
	// The WebTest request body.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_standard_web_test#body ApplicationInsightsStandardWebTest#body}
	Body *string `field:"optional" json:"body" yaml:"body"`
	// Whether the following of redirects should be enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_standard_web_test#follow_redirects_enabled ApplicationInsightsStandardWebTest#follow_redirects_enabled}
	FollowRedirectsEnabled interface{} `field:"optional" json:"followRedirectsEnabled" yaml:"followRedirectsEnabled"`
	// header block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_standard_web_test#header ApplicationInsightsStandardWebTest#header}
	Header interface{} `field:"optional" json:"header" yaml:"header"`
	// Which HTTP verb to use for the call.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_standard_web_test#http_verb ApplicationInsightsStandardWebTest#http_verb}
	HttpVerb *string `field:"optional" json:"httpVerb" yaml:"httpVerb"`
	// Whether the parsing of dependent requests should be enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_standard_web_test#parse_dependent_requests_enabled ApplicationInsightsStandardWebTest#parse_dependent_requests_enabled}
	ParseDependentRequestsEnabled interface{} `field:"optional" json:"parseDependentRequestsEnabled" yaml:"parseDependentRequestsEnabled"`
}

