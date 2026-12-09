// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package streamanalyticsreferenceinputblob


type StreamAnalyticsReferenceInputBlobSerialization struct {
	// The serialization format to use.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_reference_input_blob#type StreamAnalyticsReferenceInputBlob#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The encoding of the incoming data in the case of input and the encoding of outgoing data in the case of output.
	//
	// It currently can only be set to `UTF8`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_reference_input_blob#encoding StreamAnalyticsReferenceInputBlob#encoding}
	Encoding *string `field:"optional" json:"encoding" yaml:"encoding"`
	// The delimiter that will be used to separate comma-separated value (CSV) records.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_reference_input_blob#field_delimiter StreamAnalyticsReferenceInputBlob#field_delimiter}
	FieldDelimiter *string `field:"optional" json:"fieldDelimiter" yaml:"fieldDelimiter"`
}

