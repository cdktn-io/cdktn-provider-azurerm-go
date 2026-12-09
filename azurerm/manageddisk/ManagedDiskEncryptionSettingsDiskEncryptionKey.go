// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package manageddisk


type ManagedDiskEncryptionSettingsDiskEncryptionKey struct {
	// The URL to the Key Vault Secret used as the Disk Encryption Key.
	//
	// This can be found as `id` on the `azurerm_key_vault_secret` resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#secret_url ManagedDisk#secret_url}
	SecretUrl *string `field:"required" json:"secretUrl" yaml:"secretUrl"`
	// The ID of the source Key Vault. This can be found as `id` on the `azurerm_key_vault` resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#source_vault_id ManagedDisk#source_vault_id}
	SourceVaultId *string `field:"required" json:"sourceVaultId" yaml:"sourceVaultId"`
}

