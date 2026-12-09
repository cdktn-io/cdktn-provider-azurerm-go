// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitordatacollectionrule


type MonitorDataCollectionRuleDataFlow struct {
	// A list of destination names. An `azure_monitor_metrics` data source only allows for stream of kind `Microsoft-InsightsMetrics`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#destinations MonitorDataCollectionRule#destinations}
	Destinations *[]*string `field:"required" json:"destinations" yaml:"destinations"`
	// A list of streams.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#streams MonitorDataCollectionRule#streams}
	Streams *[]*string `field:"required" json:"streams" yaml:"streams"`
	// The built-in transform to transform stream data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#built_in_transform MonitorDataCollectionRule#built_in_transform}
	BuiltInTransform *string `field:"optional" json:"builtInTransform" yaml:"builtInTransform"`
	// The output stream of the transform. Only required if the data flow changes data to a different stream.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#output_stream MonitorDataCollectionRule#output_stream}
	OutputStream *string `field:"optional" json:"outputStream" yaml:"outputStream"`
	// The KQL query to transform stream data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#transform_kql MonitorDataCollectionRule#transform_kql}
	TransformKql *string `field:"optional" json:"transformKql" yaml:"transformKql"`
}

