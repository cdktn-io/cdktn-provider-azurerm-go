// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package devcentercatalog


type DevCenterCatalogCatalogGithub struct {
	// The Git branch of the Dev Center Catalog.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_center_catalog#branch DevCenterCatalog#branch}
	Branch *string `field:"required" json:"branch" yaml:"branch"`
	// A reference to the Key Vault Secret containing a security token to authenticate to a Git repository.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_center_catalog#key_vault_key_url DevCenterCatalog#key_vault_key_url}
	KeyVaultKeyUrl *string `field:"required" json:"keyVaultKeyUrl" yaml:"keyVaultKeyUrl"`
	// The folder where the catalog items can be found inside the repository.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_center_catalog#path DevCenterCatalog#path}
	Path *string `field:"required" json:"path" yaml:"path"`
	// The Git URI of the Dev Center Catalog.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_center_catalog#uri DevCenterCatalog#uri}
	Uri *string `field:"required" json:"uri" yaml:"uri"`
}

