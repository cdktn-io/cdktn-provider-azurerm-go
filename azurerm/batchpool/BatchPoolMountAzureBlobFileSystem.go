// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package batchpool


type BatchPoolMountAzureBlobFileSystem struct {
	// The Azure Storage Account name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#account_name BatchPool#account_name}
	AccountName *string `field:"required" json:"accountName" yaml:"accountName"`
	// The Azure Blob Storage Container name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#container_name BatchPool#container_name}
	ContainerName *string `field:"required" json:"containerName" yaml:"containerName"`
	// The relative path on compute node where the file system will be mounted.
	//
	// All file systems are mounted relative to the Batch mounts directory, accessible via the `AZ_BATCH_NODE_MOUNTS_DIR` environment variable.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#relative_mount_path BatchPool#relative_mount_path}
	RelativeMountPath *string `field:"required" json:"relativeMountPath" yaml:"relativeMountPath"`
	// The Azure Storage Account key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#account_key BatchPool#account_key}
	AccountKey *string `field:"optional" json:"accountKey" yaml:"accountKey"`
	// Additional command line options to pass to the mount command.
	//
	// These are `net use` options in Windows and `mount` options in Linux.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#blobfuse_options BatchPool#blobfuse_options}
	BlobfuseOptions *string `field:"optional" json:"blobfuseOptions" yaml:"blobfuseOptions"`
	// The ARM resource ID of the User Assigned Identity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#identity_id BatchPool#identity_id}
	IdentityId *string `field:"optional" json:"identityId" yaml:"identityId"`
	// The Azure Storage SAS token.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#sas_key BatchPool#sas_key}
	SasKey *string `field:"optional" json:"sasKey" yaml:"sasKey"`
}

