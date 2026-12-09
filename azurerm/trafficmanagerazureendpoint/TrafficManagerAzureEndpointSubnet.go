// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package trafficmanagerazureendpoint


type TrafficManagerAzureEndpointSubnet struct {
	// The first IP Address in this subnet.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_azure_endpoint#first TrafficManagerAzureEndpoint#first}
	First *string `field:"required" json:"first" yaml:"first"`
	// The last IP Address in this subnet.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_azure_endpoint#last TrafficManagerAzureEndpoint#last}
	Last *string `field:"optional" json:"last" yaml:"last"`
	// The block size (number of leading bits in the subnet mask).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_azure_endpoint#scope TrafficManagerAzureEndpoint#scope}
	Scope *float64 `field:"optional" json:"scope" yaml:"scope"`
}

