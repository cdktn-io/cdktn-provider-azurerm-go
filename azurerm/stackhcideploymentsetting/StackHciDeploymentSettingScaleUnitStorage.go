// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package stackhcideploymentsetting


type StackHciDeploymentSettingScaleUnitStorage struct {
	// The configuration mode of storage.
	//
	// If set to `Express` and your storage is configured as per best practices based on the number of nodes in the cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#configuration_mode StackHciDeploymentSetting#configuration_mode}
	ConfigurationMode *string `field:"required" json:"configurationMode" yaml:"configurationMode"`
}

