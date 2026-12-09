// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitordatacollectionrule


type MonitorDataCollectionRuleDataSourcesPrometheusForwarderLabelIncludeFilter struct {
	// The label of the filter. This label should be unique across all `label_include_filter` block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#label MonitorDataCollectionRule#label}
	Label *string `field:"required" json:"label" yaml:"label"`
	// The value of the filter.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#value MonitorDataCollectionRule#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

