// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package stackhcideploymentsetting


type StackHciDeploymentSettingScaleUnitHostNetworkIntentVirtualSwitchConfigurationOverride struct {
	// The IoV enable status for Virtual Switch.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#enable_iov StackHciDeploymentSetting#enable_iov}
	EnableIov *string `field:"optional" json:"enableIov" yaml:"enableIov"`
	// The load balancing algorithm for Virtual Switch.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#load_balancing_algorithm StackHciDeploymentSetting#load_balancing_algorithm}
	LoadBalancingAlgorithm *string `field:"optional" json:"loadBalancingAlgorithm" yaml:"loadBalancingAlgorithm"`
}

