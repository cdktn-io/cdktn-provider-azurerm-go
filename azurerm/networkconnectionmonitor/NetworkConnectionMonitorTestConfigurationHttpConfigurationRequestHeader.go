// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package networkconnectionmonitor


type NetworkConnectionMonitorTestConfigurationHttpConfigurationRequestHeader struct {
	// The name of the HTTP header.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_connection_monitor#name NetworkConnectionMonitor#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The value of the HTTP header.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_connection_monitor#value NetworkConnectionMonitor#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

