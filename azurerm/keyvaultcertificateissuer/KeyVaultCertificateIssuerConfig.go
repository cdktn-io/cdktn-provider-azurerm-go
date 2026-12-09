// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package keyvaultcertificateissuer

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type KeyVaultCertificateIssuerConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// The ID of the Key Vault.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate_issuer#key_vault_id KeyVaultCertificateIssuer#key_vault_id}
	KeyVaultId *string `field:"required" json:"keyVaultId" yaml:"keyVaultId"`
	// The name which should be used for this Key Vault Certificate Issuer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate_issuer#name KeyVaultCertificateIssuer#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the third-party Certificate Issuer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate_issuer#provider_name KeyVaultCertificateIssuer#provider_name}
	ProviderName *string `field:"required" json:"providerName" yaml:"providerName"`
	// The account number with the third-party Certificate Issuer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate_issuer#account_id KeyVaultCertificateIssuer#account_id}
	AccountId *string `field:"optional" json:"accountId" yaml:"accountId"`
	// admin block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate_issuer#admin KeyVaultCertificateIssuer#admin}
	Admin interface{} `field:"optional" json:"admin" yaml:"admin"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate_issuer#id KeyVaultCertificateIssuer#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The ID of the organization as provided to the issuer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate_issuer#org_id KeyVaultCertificateIssuer#org_id}
	OrgId *string `field:"optional" json:"orgId" yaml:"orgId"`
	// The password associated with the account and organization ID at the third-party Certificate Issuer.
	//
	// If not specified, will not overwrite any previous value.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate_issuer#password KeyVaultCertificateIssuer#password}
	Password *string `field:"optional" json:"password" yaml:"password"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate_issuer#timeouts KeyVaultCertificateIssuer#timeouts}
	Timeouts *KeyVaultCertificateIssuerTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

