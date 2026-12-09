// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package confidentialledger


type ConfidentialLedgerCertificateBasedSecurityPrincipal struct {
	// The Ledger Role to grant this Certificate Security Principal.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/confidential_ledger#ledger_role_name ConfidentialLedger#ledger_role_name}
	LedgerRoleName *string `field:"required" json:"ledgerRoleName" yaml:"ledgerRoleName"`
	// The public key, in PEM format, of the certificate used by this identity to authenticate with the Confidential Ledger.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/confidential_ledger#pem_public_key ConfidentialLedger#pem_public_key}
	PemPublicKey *string `field:"required" json:"pemPublicKey" yaml:"pemPublicKey"`
}

