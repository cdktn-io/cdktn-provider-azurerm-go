// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package batchpool


type BatchPoolMountAzureFileShare struct {
	// The Azure Storage Account key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#account_key BatchPool#account_key}
	AccountKey *string `field:"required" json:"accountKey" yaml:"accountKey"`
	// The Azure Storage Account name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#account_name BatchPool#account_name}
	AccountName *string `field:"required" json:"accountName" yaml:"accountName"`
	// The Azure Files URL. This is of the form `https://{account}.file.core.windows.net/`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#azure_file_url BatchPool#azure_file_url}
	AzureFileUrl *string `field:"required" json:"azureFileUrl" yaml:"azureFileUrl"`
	// The relative path on compute node where the file system will be mounted.
	//
	// All file systems are mounted relative to the Batch mounts directory, accessible via the `AZ_BATCH_NODE_MOUNTS_DIR` environment variable.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#relative_mount_path BatchPool#relative_mount_path}
	RelativeMountPath *string `field:"required" json:"relativeMountPath" yaml:"relativeMountPath"`
	// Additional command line options to pass to the mount command.
	//
	// These are `net use` options in Windows and `mount` options in Linux.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#mount_options BatchPool#mount_options}
	MountOptions *string `field:"optional" json:"mountOptions" yaml:"mountOptions"`
}

