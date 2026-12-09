// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package keyvaultkey

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type KeyVaultKeyConfig struct {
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
	// A list of JSON web key operations. These values are case-sensitive.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_key#key_opts KeyVaultKey#key_opts}
	KeyOpts *[]*string `field:"required" json:"keyOpts" yaml:"keyOpts"`
	// The Key Type to use for this Key Vault Key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_key#key_type KeyVaultKey#key_type}
	KeyType *string `field:"required" json:"keyType" yaml:"keyType"`
	// The ID of the Key Vault.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_key#key_vault_id KeyVaultKey#key_vault_id}
	KeyVaultId *string `field:"required" json:"keyVaultId" yaml:"keyVaultId"`
	// The name of the Key Vault Key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_key#name KeyVaultKey#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The curve to use when creating an `EC` key.
	//
	// This field will be required in a future release if `key_type` is `EC` or `EC-HSM`. The API will.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_key#curve KeyVaultKey#curve}
	Curve *string `field:"optional" json:"curve" yaml:"curve"`
	// Expiration UTC datetime (Y-m-d'T'H:M:S'Z').
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_key#expiration_date KeyVaultKey#expiration_date}
	ExpirationDate *string `field:"optional" json:"expirationDate" yaml:"expirationDate"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_key#id KeyVaultKey#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The Size of the RSA key to create in bytes.
	//
	// For example, 1024 or 2048. *Note*: This field is required if `key_type` is `RSA` or `RSA-HSM`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_key#key_size KeyVaultKey#key_size}
	KeySize *float64 `field:"optional" json:"keySize" yaml:"keySize"`
	// Key not usable before the provided UTC datetime (Y-m-d'T'H:M:S'Z').
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_key#not_before_date KeyVaultKey#not_before_date}
	NotBeforeDate *string `field:"optional" json:"notBeforeDate" yaml:"notBeforeDate"`
	// release_policy block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_key#release_policy KeyVaultKey#release_policy}
	ReleasePolicy *KeyVaultKeyReleasePolicy `field:"optional" json:"releasePolicy" yaml:"releasePolicy"`
	// rotation_policy block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_key#rotation_policy KeyVaultKey#rotation_policy}
	RotationPolicy *KeyVaultKeyRotationPolicy `field:"optional" json:"rotationPolicy" yaml:"rotationPolicy"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_key#tags KeyVaultKey#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_key#timeouts KeyVaultKey#timeouts}
	Timeouts *KeyVaultKeyTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

