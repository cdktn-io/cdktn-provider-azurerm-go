// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationgateway


type ApplicationGatewayTrustedRootCertificate struct {
	// The Name of the Trusted Root Certificate to use.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#name ApplicationGateway#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The contents of the Trusted Root Certificate which should be used.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#data ApplicationGateway#data}
	Data *string `field:"optional" json:"data" yaml:"data"`
	// The Secret ID of the (base-64 encoded unencrypted PFX) `Secret` or `Certificate` object stored in Azure KeyVault.
	//
	// You need to enable soft delete for the Key Vault to use this feature.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#key_vault_secret_id ApplicationGateway#key_vault_secret_id}
	KeyVaultSecretId *string `field:"optional" json:"keyVaultSecretId" yaml:"keyVaultSecretId"`
}

