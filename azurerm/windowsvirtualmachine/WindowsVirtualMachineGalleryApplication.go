// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package windowsvirtualmachine


type WindowsVirtualMachineGalleryApplication struct {
	// The Gallery Application Version resource ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine#version_id WindowsVirtualMachine#version_id}
	VersionId *string `field:"required" json:"versionId" yaml:"versionId"`
	// Whether the version will be automatically updated for the VM when a new Gallery Application Version is available in PIR/SIG.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine#automatic_upgrade_enabled WindowsVirtualMachine#automatic_upgrade_enabled}
	AutomaticUpgradeEnabled interface{} `field:"optional" json:"automaticUpgradeEnabled" yaml:"automaticUpgradeEnabled"`
	// The URI to an Azure Blob that will replace the default configuration for the package if provided.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine#configuration_blob_uri WindowsVirtualMachine#configuration_blob_uri}
	ConfigurationBlobUri *string `field:"optional" json:"configurationBlobUri" yaml:"configurationBlobUri"`
	// The order in which the packages have to be installed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine#order WindowsVirtualMachine#order}
	Order *float64 `field:"optional" json:"order" yaml:"order"`
	// A passthrough value for more generic context. This field can be any valid `string` value.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine#tag WindowsVirtualMachine#tag}
	Tag *string `field:"optional" json:"tag" yaml:"tag"`
	// Whether any failure for any operation in the VmApplication will fail the deployment of the VM.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine#treat_failure_as_deployment_failure_enabled WindowsVirtualMachine#treat_failure_as_deployment_failure_enabled}
	TreatFailureAsDeploymentFailureEnabled interface{} `field:"optional" json:"treatFailureAsDeploymentFailureEnabled" yaml:"treatFailureAsDeploymentFailureEnabled"`
}

