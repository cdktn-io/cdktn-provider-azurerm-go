// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package manageddisk


type ManagedDiskEncryptionSettingsKeyEncryptionKey struct {
	// The URL to the Key Vault Key used as the Key Encryption Key.
	//
	// This can be found as `id` on the `azurerm_key_vault_key` resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#key_url ManagedDisk#key_url}
	KeyUrl *string `field:"required" json:"keyUrl" yaml:"keyUrl"`
	// The ID of the source Key Vault. This can be found as `id` on the `azurerm_key_vault` resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#source_vault_id ManagedDisk#source_vault_id}
	SourceVaultId *string `field:"required" json:"sourceVaultId" yaml:"sourceVaultId"`
}

