// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storageaccount


type StorageAccountBlobPropertiesRestorePolicy struct {
	// The number of days that the blob can be restored, between `1` and `365` days.
	//
	// This must be less than the `days` specified for `delete_retention_policy`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#days StorageAccount#days}
	Days *float64 `field:"required" json:"days" yaml:"days"`
}

