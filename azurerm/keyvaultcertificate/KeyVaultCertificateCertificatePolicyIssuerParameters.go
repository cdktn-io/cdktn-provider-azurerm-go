// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package keyvaultcertificate


type KeyVaultCertificateCertificatePolicyIssuerParameters struct {
	// The name of the Certificate Issuer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate#name KeyVaultCertificate#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

