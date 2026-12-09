// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package diskencryptionset

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DiskEncryptionSetConfig struct {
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
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/disk_encryption_set#identity DiskEncryptionSet#identity}
	Identity *DiskEncryptionSetIdentity `field:"required" json:"identity" yaml:"identity"`
	// The URL to a Key Vault Key (either from a Key Vault Key, or the Key URL for the Key Vault Secret).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/disk_encryption_set#key_vault_key_id DiskEncryptionSet#key_vault_key_id}
	KeyVaultKeyId *string `field:"required" json:"keyVaultKeyId" yaml:"keyVaultKeyId"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/disk_encryption_set#location DiskEncryptionSet#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Disk Encryption Set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/disk_encryption_set#name DiskEncryptionSet#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/disk_encryption_set#resource_group_name DiskEncryptionSet#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// Boolean flag to specify whether Azure Disk Encryption Set automatically rotates the encryption Key to latest version.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/disk_encryption_set#auto_key_rotation_enabled DiskEncryptionSet#auto_key_rotation_enabled}
	AutoKeyRotationEnabled interface{} `field:"optional" json:"autoKeyRotationEnabled" yaml:"autoKeyRotationEnabled"`
	// The type of key used to encrypt the data of the disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/disk_encryption_set#encryption_type DiskEncryptionSet#encryption_type}
	EncryptionType *string `field:"optional" json:"encryptionType" yaml:"encryptionType"`
	// Multi-tenant application client ID to access Key Vault in a different tenant.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/disk_encryption_set#federated_client_id DiskEncryptionSet#federated_client_id}
	FederatedClientId *string `field:"optional" json:"federatedClientId" yaml:"federatedClientId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/disk_encryption_set#id DiskEncryptionSet#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/disk_encryption_set#tags DiskEncryptionSet#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/disk_encryption_set#timeouts DiskEncryptionSet#timeouts}
	Timeouts *DiskEncryptionSetTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

