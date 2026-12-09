// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package managedlustrefilesystem


type ManagedLustreFileSystemRootSquash struct {
	// Squash mode of the AML file system.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_lustre_file_system#mode ManagedLustreFileSystem#mode}
	Mode *string `field:"required" json:"mode" yaml:"mode"`
	// NID IP Address list(s) to be added to the TrustedSystems, separated by semicolons.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_lustre_file_system#no_squash_nids ManagedLustreFileSystem#no_squash_nids}
	NoSquashNids *string `field:"required" json:"noSquashNids" yaml:"noSquashNids"`
	// The GID to be used for the root squash.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_lustre_file_system#squash_gid ManagedLustreFileSystem#squash_gid}
	SquashGid *float64 `field:"optional" json:"squashGid" yaml:"squashGid"`
	// The UID to be used for the root squash.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_lustre_file_system#squash_uid ManagedLustreFileSystem#squash_uid}
	SquashUid *float64 `field:"optional" json:"squashUid" yaml:"squashUid"`
}

