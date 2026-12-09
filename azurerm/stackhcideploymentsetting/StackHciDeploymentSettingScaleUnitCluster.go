// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package stackhcideploymentsetting


type StackHciDeploymentSettingScaleUnitCluster struct {
	// The Azure blob service endpoint, for example, `core.windows.net`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#azure_service_endpoint StackHciDeploymentSetting#azure_service_endpoint}
	AzureServiceEndpoint *string `field:"required" json:"azureServiceEndpoint" yaml:"azureServiceEndpoint"`
	// The Azure Storage Account name of the cloud witness for the Azure Stack HCI cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#cloud_account_name StackHciDeploymentSetting#cloud_account_name}
	CloudAccountName *string `field:"required" json:"cloudAccountName" yaml:"cloudAccountName"`
	// The name of the cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#name StackHciDeploymentSetting#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The fileshare path of the local witness for the Azure Stack HCI cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#witness_path StackHciDeploymentSetting#witness_path}
	WitnessPath *string `field:"required" json:"witnessPath" yaml:"witnessPath"`
	// The type of the witness.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#witness_type StackHciDeploymentSetting#witness_type}
	WitnessType *string `field:"required" json:"witnessType" yaml:"witnessType"`
}

