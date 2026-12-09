// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package streamanalyticsfunctionjavascriptudf


type StreamAnalyticsFunctionJavascriptUdfInput struct {
	// The Data Type for the Input Argument of this JavaScript Function.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_function_javascript_udf#type StreamAnalyticsFunctionJavascriptUdf#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// Whether this input parameter is a configuration parameter.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_function_javascript_udf#configuration_parameter StreamAnalyticsFunctionJavascriptUdf#configuration_parameter}
	ConfigurationParameter interface{} `field:"optional" json:"configurationParameter" yaml:"configurationParameter"`
}

