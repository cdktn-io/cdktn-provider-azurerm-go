// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package stackhcideploymentsetting


type StackHciDeploymentSettingScaleUnitHostNetworkIntentAdapterPropertyOverride struct {
	// The jumbo frame size of the adapter. This parameter should only be modified based on your OEM guidance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#jumbo_packet StackHciDeploymentSetting#jumbo_packet}
	JumboPacket *string `field:"optional" json:"jumboPacket" yaml:"jumboPacket"`
	// The network direct of the adapter. This parameter should only be modified based on your OEM guidance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#network_direct StackHciDeploymentSetting#network_direct}
	NetworkDirect *string `field:"optional" json:"networkDirect" yaml:"networkDirect"`
	// The network direct technology of the adapter. This parameter should only be modified based on your OEM guidance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#network_direct_technology StackHciDeploymentSetting#network_direct_technology}
	NetworkDirectTechnology *string `field:"optional" json:"networkDirectTechnology" yaml:"networkDirectTechnology"`
}

