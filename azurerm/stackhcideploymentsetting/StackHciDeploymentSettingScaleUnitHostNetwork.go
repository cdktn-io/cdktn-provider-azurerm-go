// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package stackhcideploymentsetting


type StackHciDeploymentSettingScaleUnitHostNetwork struct {
	// intent block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#intent StackHciDeploymentSetting#intent}
	Intent interface{} `field:"required" json:"intent" yaml:"intent"`
	// storage_network block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#storage_network StackHciDeploymentSetting#storage_network}
	StorageNetwork interface{} `field:"required" json:"storageNetwork" yaml:"storageNetwork"`
	// Whether allows users to specify IPs and Mask for Storage NICs when Network ATC is not assigning the IPs for storage automatically.
	//
	// Optional parameter required only for [3 nodes switchless deployments](https://learn.microsoft.com/azure-stack/hci/concepts/physical-network-requirements?tabs=overview%2C23H2reqs#using-switchless).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#storage_auto_ip_enabled StackHciDeploymentSetting#storage_auto_ip_enabled}
	StorageAutoIpEnabled interface{} `field:"optional" json:"storageAutoIpEnabled" yaml:"storageAutoIpEnabled"`
	// How the storage adapters between nodes are connected either switch or switch less.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#storage_connectivity_switchless_enabled StackHciDeploymentSetting#storage_connectivity_switchless_enabled}
	StorageConnectivitySwitchlessEnabled interface{} `field:"optional" json:"storageConnectivitySwitchlessEnabled" yaml:"storageConnectivitySwitchlessEnabled"`
}

