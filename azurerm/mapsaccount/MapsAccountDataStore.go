// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mapsaccount


type MapsAccountDataStore struct {
	// The name given to the linked Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/maps_account#unique_name MapsAccount#unique_name}
	UniqueName *string `field:"required" json:"uniqueName" yaml:"uniqueName"`
	// The ID of the Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/maps_account#storage_account_id MapsAccount#storage_account_id}
	StorageAccountId *string `field:"optional" json:"storageAccountId" yaml:"storageAccountId"`
}

