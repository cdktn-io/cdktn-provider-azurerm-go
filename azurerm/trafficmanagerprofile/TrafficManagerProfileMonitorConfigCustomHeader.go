// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package trafficmanagerprofile


type TrafficManagerProfileMonitorConfigCustomHeader struct {
	// The name of the custom header.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_profile#name TrafficManagerProfile#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The value of custom header. Applicable for HTTP and HTTPS protocol.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_profile#value TrafficManagerProfile#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

