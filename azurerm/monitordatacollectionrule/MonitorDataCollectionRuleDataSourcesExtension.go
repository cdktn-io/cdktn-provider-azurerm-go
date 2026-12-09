// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitordatacollectionrule


type MonitorDataCollectionRuleDataSourcesExtension struct {
	// The name of the VM extension.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#extension_name MonitorDataCollectionRule#extension_name}
	ExtensionName *string `field:"required" json:"extensionName" yaml:"extensionName"`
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
	// A JSON String which specifies the extension setting.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#extension_json MonitorDataCollectionRule#extension_json}
	ExtensionJson *string `field:"optional" json:"extensionJson" yaml:"extensionJson"`
	// A list of data sources this extension needs data from.
	//
	// An item should be a name of a supported data source which produces only one stream. Supported data sources type: `performance_counter`, `windows_event_log`, and `syslog`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#input_data_sources MonitorDataCollectionRule#input_data_sources}
	InputDataSources *[]*string `field:"optional" json:"inputDataSources" yaml:"inputDataSources"`
}

