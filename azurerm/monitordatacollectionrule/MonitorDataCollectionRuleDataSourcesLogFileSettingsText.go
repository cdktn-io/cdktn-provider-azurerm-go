// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitordatacollectionrule


type MonitorDataCollectionRuleDataSourcesLogFileSettingsText struct {
	// The timestamp format of the text log files.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#record_start_timestamp_format MonitorDataCollectionRule#record_start_timestamp_format}
	RecordStartTimestampFormat *string `field:"required" json:"recordStartTimestampFormat" yaml:"recordStartTimestampFormat"`
}

