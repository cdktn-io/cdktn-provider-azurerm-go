// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package keyvaultkey


type KeyVaultKeyRotationPolicyAutomatic struct {
	// Rotate automatically at a duration after create as an [ISO 8601 duration](https://en.wikipedia.org/wiki/ISO_8601#Durations).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_key#time_after_creation KeyVaultKey#time_after_creation}
	TimeAfterCreation *string `field:"optional" json:"timeAfterCreation" yaml:"timeAfterCreation"`
	// Rotate automatically at a duration before expiry as an [ISO 8601 duration](https://en.wikipedia.org/wiki/ISO_8601#Durations).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_key#time_before_expiry KeyVaultKey#time_before_expiry}
	TimeBeforeExpiry *string `field:"optional" json:"timeBeforeExpiry" yaml:"timeBeforeExpiry"`
}

