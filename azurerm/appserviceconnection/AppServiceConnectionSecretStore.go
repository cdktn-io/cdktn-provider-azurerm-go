// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package appserviceconnection


type AppServiceConnectionSecretStore struct {
	// The Key Vault ID to store secret.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_service_connection#key_vault_id AppServiceConnection#key_vault_id}
	KeyVaultId *string `field:"required" json:"keyVaultId" yaml:"keyVaultId"`
}

