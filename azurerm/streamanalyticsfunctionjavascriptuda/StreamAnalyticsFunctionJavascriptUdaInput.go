// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package streamanalyticsfunctionjavascriptuda


type StreamAnalyticsFunctionJavascriptUdaInput struct {
	// The input data type of this JavaScript Function.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_function_javascript_uda#type StreamAnalyticsFunctionJavascriptUda#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// Whether this input parameter is a configuration parameter.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_function_javascript_uda#configuration_parameter StreamAnalyticsFunctionJavascriptUda#configuration_parameter}
	ConfigurationParameter interface{} `field:"optional" json:"configurationParameter" yaml:"configurationParameter"`
}

