// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package keyvaultcertificate


type KeyVaultCertificateCertificate struct {
	// The base64-encoded certificate contents.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate#contents KeyVaultCertificate#contents}
	Contents *string `field:"required" json:"contents" yaml:"contents"`
	// The password associated with the certificate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate#password KeyVaultCertificate#password}
	Password *string `field:"optional" json:"password" yaml:"password"`
}

