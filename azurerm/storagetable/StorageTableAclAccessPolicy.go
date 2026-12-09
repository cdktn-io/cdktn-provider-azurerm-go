// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storagetable


type StorageTableAclAccessPolicy struct {
	// The ISO8061 UTC time at which this Access Policy should be valid until.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_table#expiry StorageTable#expiry}
	Expiry *string `field:"required" json:"expiry" yaml:"expiry"`
	// The permissions which should associated with this Shared Identifier.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_table#permissions StorageTable#permissions}
	Permissions *string `field:"required" json:"permissions" yaml:"permissions"`
	// The ISO8061 UTC time at which this Access Policy should be valid from.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_table#start StorageTable#start}
	Start *string `field:"required" json:"start" yaml:"start"`
}

