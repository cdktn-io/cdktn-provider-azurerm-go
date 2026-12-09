// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package confidentialledger


type ConfidentialLedgerAzureadBasedServicePrincipal struct {
	// The Ledger Role to grant this AzureAD Service Principal.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/confidential_ledger#ledger_role_name ConfidentialLedger#ledger_role_name}
	LedgerRoleName *string `field:"required" json:"ledgerRoleName" yaml:"ledgerRoleName"`
	// The Principal ID of the AzureAD Service Principal.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/confidential_ledger#principal_id ConfidentialLedger#principal_id}
	PrincipalId *string `field:"required" json:"principalId" yaml:"principalId"`
	// The Tenant ID for this AzureAD Service Principal.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/confidential_ledger#tenant_id ConfidentialLedger#tenant_id}
	TenantId *string `field:"required" json:"tenantId" yaml:"tenantId"`
}

