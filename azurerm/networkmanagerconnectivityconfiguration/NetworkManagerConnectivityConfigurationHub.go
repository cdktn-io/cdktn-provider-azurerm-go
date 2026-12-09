// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package networkmanagerconnectivityconfiguration


type NetworkManagerConnectivityConfigurationHub struct {
	// The resource ID used as hub in Hub And Spoke topology.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_connectivity_configuration#resource_id NetworkManagerConnectivityConfiguration#resource_id}
	ResourceId *string `field:"required" json:"resourceId" yaml:"resourceId"`
	// The resource Type used as hub in Hub And Spoke topology.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_connectivity_configuration#resource_type NetworkManagerConnectivityConfiguration#resource_type}
	ResourceType *string `field:"required" json:"resourceType" yaml:"resourceType"`
}

