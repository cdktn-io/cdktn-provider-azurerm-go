// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitordatacollectionrule


type MonitorDataCollectionRuleStreamDeclaration struct {
	// column block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#column MonitorDataCollectionRule#column}
	Column interface{} `field:"required" json:"column" yaml:"column"`
	// The name of the custom stream.
	//
	// This name should be unique across all `stream_declaration` blocks and must begin with a prefix of `Custom-`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#stream_name MonitorDataCollectionRule#stream_name}
	StreamName *string `field:"required" json:"streamName" yaml:"streamName"`
}

