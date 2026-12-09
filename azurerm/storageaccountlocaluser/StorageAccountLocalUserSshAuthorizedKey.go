// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storageaccountlocaluser


type StorageAccountLocalUserSshAuthorizedKey struct {
	// The public key value of this SSH authorized key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_local_user#key StorageAccountLocalUser#key}
	Key *string `field:"required" json:"key" yaml:"key"`
	// The description of this SSH authorized key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_local_user#description StorageAccountLocalUser#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
}

