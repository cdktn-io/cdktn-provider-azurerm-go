// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storageaccount


type StorageAccountBlobPropertiesDeleteRetentionPolicy struct {
	// The number of days that the blob should be retained, between `1` and `365` days.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#days StorageAccount#days}
	Days *float64 `field:"optional" json:"days" yaml:"days"`
	// Whether permanent deletion of the soft deleted blob versions and snapshots is allowed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#permanent_delete_enabled StorageAccount#permanent_delete_enabled}
	PermanentDeleteEnabled interface{} `field:"optional" json:"permanentDeleteEnabled" yaml:"permanentDeleteEnabled"`
}

