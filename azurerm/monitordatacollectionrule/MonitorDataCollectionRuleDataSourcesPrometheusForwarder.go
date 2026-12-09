// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitordatacollectionrule


type MonitorDataCollectionRuleDataSourcesPrometheusForwarder struct {
	// The name which should be used for this data source.
	//
	// This name should be unique across all data sources regardless of type within the Data Collection Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#name MonitorDataCollectionRule#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// A list of streams that this data source will be sent to.
	//
	// A stream indicates what schema will be used for this data and usually what table in Log Analytics the data will be sent to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#streams MonitorDataCollectionRule#streams}
	Streams *[]*string `field:"required" json:"streams" yaml:"streams"`
	// label_include_filter block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#label_include_filter MonitorDataCollectionRule#label_include_filter}
	LabelIncludeFilter interface{} `field:"optional" json:"labelIncludeFilter" yaml:"labelIncludeFilter"`
}

