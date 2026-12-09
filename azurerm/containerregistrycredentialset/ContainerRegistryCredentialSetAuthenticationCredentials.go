// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerregistrycredentialset


type ContainerRegistryCredentialSetAuthenticationCredentials struct {
	// The URI of the secret containing the password in a Key Vault.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_credential_set#password_secret_id ContainerRegistryCredentialSet#password_secret_id}
	PasswordSecretId *string `field:"required" json:"passwordSecretId" yaml:"passwordSecretId"`
	// The URI of the secret containing the username in a Key Vault.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_credential_set#username_secret_id ContainerRegistryCredentialSet#username_secret_id}
	UsernameSecretId *string `field:"required" json:"usernameSecretId" yaml:"usernameSecretId"`
}

