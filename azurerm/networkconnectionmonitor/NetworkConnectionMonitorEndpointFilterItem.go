// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package networkconnectionmonitor


type NetworkConnectionMonitorEndpointFilterItem struct {
	// The address of the filter item.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_connection_monitor#address NetworkConnectionMonitor#address}
	Address *string `field:"optional" json:"address" yaml:"address"`
	// The type of items included in the filter.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_connection_monitor#type NetworkConnectionMonitor#type}
	Type *string `field:"optional" json:"type" yaml:"type"`
}

