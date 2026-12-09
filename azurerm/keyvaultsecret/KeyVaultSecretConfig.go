// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package keyvaultsecret

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type KeyVaultSecretConfig struct {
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_secret#key_vault_id KeyVaultSecret#key_vault_id}
	KeyVaultId *string `field:"required" json:"keyVaultId" yaml:"keyVaultId"`
	// The name of the Key Vault Secret.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_secret#name KeyVaultSecret#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The content type for the Key Vault Secret.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_secret#content_type KeyVaultSecret#content_type}
	ContentType *string `field:"optional" json:"contentType" yaml:"contentType"`
	// Expiration UTC datetime (Y-m-d'T'H:M:S'Z').
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_secret#expiration_date KeyVaultSecret#expiration_date}
	ExpirationDate *string `field:"optional" json:"expirationDate" yaml:"expirationDate"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_secret#id KeyVaultSecret#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Key not usable before the provided UTC datetime (Y-m-d'T'H:M:S'Z').
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_secret#not_before_date KeyVaultSecret#not_before_date}
	NotBeforeDate *string `field:"optional" json:"notBeforeDate" yaml:"notBeforeDate"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_secret#tags KeyVaultSecret#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_secret#timeouts KeyVaultSecret#timeouts}
	Timeouts *KeyVaultSecretTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The value of the Key Vault Secret.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_secret#value KeyVaultSecret#value}
	Value *string `field:"optional" json:"value" yaml:"value"`
	// The value of the Key Vault Secret.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_secret#value_wo KeyVaultSecret#value_wo}
	ValueWo *string `field:"optional" json:"valueWo" yaml:"valueWo"`
	// An integer value used to trigger an update for `value_wo`. This property should be incremented when updating `value_wo`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_secret#value_wo_version KeyVaultSecret#value_wo_version}
	ValueWoVersion *float64 `field:"optional" json:"valueWoVersion" yaml:"valueWoVersion"`
}

