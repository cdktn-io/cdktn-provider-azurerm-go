// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package managedlustrefilesystem


type ManagedLustreFileSystemHsmSetting struct {
	// The resource ID of the Storage Container that is used for hydrating the namespace and archiving from the namespace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_lustre_file_system#container_id ManagedLustreFileSystem#container_id}
	ContainerId *string `field:"required" json:"containerId" yaml:"containerId"`
	// The resource ID of the Storage Container that is used for logging events and errors.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_lustre_file_system#logging_container_id ManagedLustreFileSystem#logging_container_id}
	LoggingContainerId *string `field:"required" json:"loggingContainerId" yaml:"loggingContainerId"`
	// The import prefix for the Azure Managed Lustre File System.
	//
	// Only blobs in the non-logging container that start with this path/prefix get hydrated into the cluster namespace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_lustre_file_system#import_prefix ManagedLustreFileSystem#import_prefix}
	ImportPrefix *string `field:"optional" json:"importPrefix" yaml:"importPrefix"`
}

