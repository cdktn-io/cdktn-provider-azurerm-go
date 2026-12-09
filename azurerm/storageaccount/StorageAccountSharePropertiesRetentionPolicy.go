// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storageaccount


type StorageAccountSharePropertiesRetentionPolicy struct {
	// The number of days that the `azurerm_storage_share` should be retained, between `1` and `365` days.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#days StorageAccount#days}
	Days *float64 `field:"optional" json:"days" yaml:"days"`
}

