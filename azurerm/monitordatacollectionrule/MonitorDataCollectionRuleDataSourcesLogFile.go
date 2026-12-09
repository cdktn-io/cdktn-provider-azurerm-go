// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitordatacollectionrule


type MonitorDataCollectionRuleDataSourcesLogFile struct {
	// A list of file patterns where the log files are located. For example, `C:\\JavaLogs\\*.log`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#file_patterns MonitorDataCollectionRule#file_patterns}
	FilePatterns *[]*string `field:"required" json:"filePatterns" yaml:"filePatterns"`
	// The data format of the log files.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#format MonitorDataCollectionRule#format}
	Format *string `field:"required" json:"format" yaml:"format"`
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
	// settings block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#settings MonitorDataCollectionRule#settings}
	Settings *MonitorDataCollectionRuleDataSourcesLogFileSettings `field:"optional" json:"settings" yaml:"settings"`
}

