// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package snapshot


type SnapshotEncryptionSettingsDiskEncryptionKey struct {
	// The URL to the Key Vault Secret used as the Disk Encryption Key.
	//
	// This can be found as `id` on the `azurerm_key_vault_secret` resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/snapshot#secret_url Snapshot#secret_url}
	SecretUrl *string `field:"required" json:"secretUrl" yaml:"secretUrl"`
	// The ID of the source Key Vault. This can be found as `id` on the `azurerm_key_vault` resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/snapshot#source_vault_id Snapshot#source_vault_id}
	SourceVaultId *string `field:"required" json:"sourceVaultId" yaml:"sourceVaultId"`
}

