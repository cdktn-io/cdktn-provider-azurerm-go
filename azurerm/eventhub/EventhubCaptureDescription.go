// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventhub


type EventhubCaptureDescription struct {
	// destination block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventhub#destination Eventhub#destination}
	Destination *EventhubCaptureDescriptionDestination `field:"required" json:"destination" yaml:"destination"`
	// Whether the Capture Description is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventhub#enabled Eventhub#enabled}
	Enabled interface{} `field:"required" json:"enabled" yaml:"enabled"`
	// The Encoding used for the Capture Description.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventhub#encoding Eventhub#encoding}
	Encoding *string `field:"required" json:"encoding" yaml:"encoding"`
	// The time interval in seconds at which the capture will happen.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventhub#interval_in_seconds Eventhub#interval_in_seconds}
	IntervalInSeconds *float64 `field:"optional" json:"intervalInSeconds" yaml:"intervalInSeconds"`
	// The amount of data built up in your EventHub before a Capture Operation occurs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventhub#size_limit_in_bytes Eventhub#size_limit_in_bytes}
	SizeLimitInBytes *float64 `field:"optional" json:"sizeLimitInBytes" yaml:"sizeLimitInBytes"`
	// Whether empty files should not be emitted if no events occur during the Capture time window.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventhub#skip_empty_archives Eventhub#skip_empty_archives}
	SkipEmptyArchives interface{} `field:"optional" json:"skipEmptyArchives" yaml:"skipEmptyArchives"`
}

