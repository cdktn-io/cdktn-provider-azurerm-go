// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package batchpool


type BatchPoolMountCifsMount struct {
	// The password to use for authentication against the CIFS file system.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#password BatchPool#password}
	Password *string `field:"required" json:"password" yaml:"password"`
	// The relative path on compute node where the file system will be mounted.
	//
	// All file systems are mounted relative to the Batch mounts directory, accessible via the `AZ_BATCH_NODE_MOUNTS_DIR` environment variable.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#relative_mount_path BatchPool#relative_mount_path}
	RelativeMountPath *string `field:"required" json:"relativeMountPath" yaml:"relativeMountPath"`
	// The URI of the file system to mount.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#source BatchPool#source}
	Source *string `field:"required" json:"source" yaml:"source"`
	// The user to use for authentication against the CIFS file system.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#user_name BatchPool#user_name}
	UserName *string `field:"required" json:"userName" yaml:"userName"`
	// Additional command line options to pass to the mount command.
	//
	// These are `net use` options in Windows and `mount` options in Linux.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#mount_options BatchPool#mount_options}
	MountOptions *string `field:"optional" json:"mountOptions" yaml:"mountOptions"`
}

