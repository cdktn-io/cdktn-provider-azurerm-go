// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package searchservicedatasourceblob


type SearchServiceDatasourceBlobEncryptionKey struct {
	// The ID of the Key Vault Key used for encryption.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service_datasource_blob#key_vault_key_id SearchServiceDatasourceBlob#key_vault_key_id}
	KeyVaultKeyId *string `field:"required" json:"keyVaultKeyId" yaml:"keyVaultKeyId"`
	// The Client ID of the Microsoft Entra ID application used for authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service_datasource_blob#client_id SearchServiceDatasourceBlob#client_id}
	ClientId *string `field:"optional" json:"clientId" yaml:"clientId"`
	// The Client Secret of the Microsoft Entra ID application used for authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service_datasource_blob#client_secret SearchServiceDatasourceBlob#client_secret}
	ClientSecret *string `field:"optional" json:"clientSecret" yaml:"clientSecret"`
}

