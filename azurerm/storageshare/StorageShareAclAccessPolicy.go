// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storageshare


type StorageShareAclAccessPolicy struct {
	// The permissions which should be associated with this Shared Identifier.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_share#permissions StorageShare#permissions}
	Permissions *string `field:"required" json:"permissions" yaml:"permissions"`
	// The time at which this Access Policy should be valid until, in RFC3339 format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_share#expiry StorageShare#expiry}
	Expiry *string `field:"optional" json:"expiry" yaml:"expiry"`
	// The time at which this Access Policy should be valid from, in RFC3339 format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_share#start StorageShare#start}
	Start *string `field:"optional" json:"start" yaml:"start"`
}

