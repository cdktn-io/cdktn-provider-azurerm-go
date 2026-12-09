// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package stackhcideploymentsetting


type StackHciDeploymentSettingScaleUnitHostNetworkStorageNetwork struct {
	// The name of the storage network.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#name StackHciDeploymentSetting#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the network adapter.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#network_adapter_name StackHciDeploymentSetting#network_adapter_name}
	NetworkAdapterName *string `field:"required" json:"networkAdapterName" yaml:"networkAdapterName"`
	// The ID for the VLAN storage network.
	//
	// This setting is applied to the network interfaces that route the storage and VM migration traffic.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#vlan_id StackHciDeploymentSetting#vlan_id}
	VlanId *string `field:"required" json:"vlanId" yaml:"vlanId"`
}

