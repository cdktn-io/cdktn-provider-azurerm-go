// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package streamanalyticsoutputeventhub


type StreamAnalyticsOutputEventhubSerialization struct {
	// The serialization format used for outgoing data streams.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_output_eventhub#type StreamAnalyticsOutputEventhub#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The encoding of the incoming data in the case of input and the encoding of outgoing data in the case of output.
	//
	// It currently can only be set to `UTF8`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_output_eventhub#encoding StreamAnalyticsOutputEventhub#encoding}
	Encoding *string `field:"optional" json:"encoding" yaml:"encoding"`
	// The delimiter that will be used to separate comma-separated value (CSV) records.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_output_eventhub#field_delimiter StreamAnalyticsOutputEventhub#field_delimiter}
	FieldDelimiter *string `field:"optional" json:"fieldDelimiter" yaml:"fieldDelimiter"`
	// The format of the JSON the output will be written in.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_output_eventhub#format StreamAnalyticsOutputEventhub#format}
	Format *string `field:"optional" json:"format" yaml:"format"`
}

