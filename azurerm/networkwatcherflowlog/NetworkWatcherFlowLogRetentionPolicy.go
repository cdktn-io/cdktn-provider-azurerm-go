// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package networkwatcherflowlog


type NetworkWatcherFlowLogRetentionPolicy struct {
	// The number of days to retain flow log records.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_watcher_flow_log#days NetworkWatcherFlowLog#days}
	Days *float64 `field:"required" json:"days" yaml:"days"`
	// Boolean flag to enable/disable retention.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_watcher_flow_log#enabled NetworkWatcherFlowLog#enabled}
	Enabled interface{} `field:"required" json:"enabled" yaml:"enabled"`
}

