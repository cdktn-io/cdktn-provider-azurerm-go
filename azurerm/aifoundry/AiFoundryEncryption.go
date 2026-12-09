// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package aifoundry


type AiFoundryEncryption struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/ai_foundry#key_id AiFoundry#key_id}.
	KeyId *string `field:"required" json:"keyId" yaml:"keyId"`
	// The ID of the Key Vault.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/ai_foundry#key_vault_id AiFoundry#key_vault_id}
	KeyVaultId *string `field:"required" json:"keyVaultId" yaml:"keyVaultId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/ai_foundry#user_assigned_identity_id AiFoundry#user_assigned_identity_id}.
	UserAssignedIdentityId *string `field:"optional" json:"userAssignedIdentityId" yaml:"userAssignedIdentityId"`
}

