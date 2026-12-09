// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package appconfiguration


type AppConfigurationEncryption struct {
	// The client ID of the identity which will be used to access Key Vault.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration#identity_client_id AppConfiguration#identity_client_id}
	IdentityClientId *string `field:"optional" json:"identityClientId" yaml:"identityClientId"`
	// The URI of the Key Vault Key used to encrypt data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration#key_vault_key_identifier AppConfiguration#key_vault_key_identifier}
	KeyVaultKeyIdentifier *string `field:"optional" json:"keyVaultKeyIdentifier" yaml:"keyVaultKeyIdentifier"`
}

