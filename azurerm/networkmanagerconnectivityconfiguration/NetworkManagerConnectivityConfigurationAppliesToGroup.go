// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package networkmanagerconnectivityconfiguration


type NetworkManagerConnectivityConfigurationAppliesToGroup struct {
	// The group connectivity type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_connectivity_configuration#group_connectivity NetworkManagerConnectivityConfiguration#group_connectivity}
	GroupConnectivity *string `field:"required" json:"groupConnectivity" yaml:"groupConnectivity"`
	// The resource ID of Network Group which the configuration applies to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_connectivity_configuration#network_group_id NetworkManagerConnectivityConfiguration#network_group_id}
	NetworkGroupId *string `field:"required" json:"networkGroupId" yaml:"networkGroupId"`
	// Whether global mesh is supported for this group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_connectivity_configuration#global_mesh_enabled NetworkManagerConnectivityConfiguration#global_mesh_enabled}
	GlobalMeshEnabled interface{} `field:"optional" json:"globalMeshEnabled" yaml:"globalMeshEnabled"`
	// Whether the hub gateway is used.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_connectivity_configuration#use_hub_gateway NetworkManagerConnectivityConfiguration#use_hub_gateway}
	UseHubGateway interface{} `field:"optional" json:"useHubGateway" yaml:"useHubGateway"`
}

