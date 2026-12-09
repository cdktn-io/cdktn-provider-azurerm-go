// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package keyvaultkey


type KeyVaultKeyRotationPolicy struct {
	// automatic block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_key#automatic KeyVaultKey#automatic}
	Automatic *KeyVaultKeyRotationPolicyAutomatic `field:"optional" json:"automatic" yaml:"automatic"`
	// Expire a Key Vault Key after given duration as an [ISO 8601 duration](https://en.wikipedia.org/wiki/ISO_8601#Durations).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_key#expire_after KeyVaultKey#expire_after}
	ExpireAfter *string `field:"optional" json:"expireAfter" yaml:"expireAfter"`
	// Notify at a given duration before expiry as an [ISO 8601 duration](https://en.wikipedia.org/wiki/ISO_8601#Durations).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_key#notify_before_expiry KeyVaultKey#notify_before_expiry}
	NotifyBeforeExpiry *string `field:"optional" json:"notifyBeforeExpiry" yaml:"notifyBeforeExpiry"`
}

