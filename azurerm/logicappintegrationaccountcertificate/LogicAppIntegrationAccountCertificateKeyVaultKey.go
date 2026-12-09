// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package logicappintegrationaccountcertificate


type LogicAppIntegrationAccountCertificateKeyVaultKey struct {
	// The name of Key Vault Key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_integration_account_certificate#key_name LogicAppIntegrationAccountCertificate#key_name}
	KeyName *string `field:"required" json:"keyName" yaml:"keyName"`
	// The ID of the Key Vault.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_integration_account_certificate#key_vault_id LogicAppIntegrationAccountCertificate#key_vault_id}
	KeyVaultId *string `field:"required" json:"keyVaultId" yaml:"keyVaultId"`
	// The version of Key Vault Key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_integration_account_certificate#key_version LogicAppIntegrationAccountCertificate#key_version}
	KeyVersion *string `field:"optional" json:"keyVersion" yaml:"keyVersion"`
}

