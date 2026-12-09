// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storageaccount


type StorageAccountSasPolicy struct {
	// The SAS expiration period in format of `DD.HH:MM:SS`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#expiration_period StorageAccount#expiration_period}
	ExpirationPeriod *string `field:"required" json:"expirationPeriod" yaml:"expirationPeriod"`
	// The SAS expiration action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#expiration_action StorageAccount#expiration_action}
	ExpirationAction *string `field:"optional" json:"expirationAction" yaml:"expirationAction"`
}

