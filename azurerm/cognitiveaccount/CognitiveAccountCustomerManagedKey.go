// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitiveaccount


type CognitiveAccountCustomerManagedKey struct {
	// The ID of the Key Vault Key which should be used to Encrypt the data in this Cognitive Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_account#key_vault_key_id CognitiveAccount#key_vault_key_id}
	KeyVaultKeyId *string `field:"required" json:"keyVaultKeyId" yaml:"keyVaultKeyId"`
	// The Client ID of the User Assigned Identity that has access to the key.
	//
	// This property only needs to be specified when there're multiple identities attached to the Cognitive Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_account#identity_client_id CognitiveAccount#identity_client_id}
	IdentityClientId *string `field:"optional" json:"identityClientId" yaml:"identityClientId"`
}

