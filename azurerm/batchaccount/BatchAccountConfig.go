// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package batchaccount

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type BatchAccountConfig struct {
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
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_account#location BatchAccount#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Batch Account. Only lowercase Alphanumeric characters allowed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_account#name BatchAccount#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_account#resource_group_name BatchAccount#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The allowed authentication mode for the Batch Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_account#allowed_authentication_modes BatchAccount#allowed_authentication_modes}
	AllowedAuthenticationModes *[]*string `field:"optional" json:"allowedAuthenticationModes" yaml:"allowedAuthenticationModes"`
	// Whether customer managed key encryption should be used to encrypt Batch Account data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_account#encryption BatchAccount#encryption}
	Encryption interface{} `field:"optional" json:"encryption" yaml:"encryption"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_account#id BatchAccount#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_account#identity BatchAccount#identity}
	Identity *BatchAccountIdentity `field:"optional" json:"identity" yaml:"identity"`
	// key_vault_reference block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_account#key_vault_reference BatchAccount#key_vault_reference}
	KeyVaultReference *BatchAccountKeyVaultReference `field:"optional" json:"keyVaultReference" yaml:"keyVaultReference"`
	// network_profile block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_account#network_profile BatchAccount#network_profile}
	NetworkProfile *BatchAccountNetworkProfile `field:"optional" json:"networkProfile" yaml:"networkProfile"`
	// The mode to use for pool allocation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_account#pool_allocation_mode BatchAccount#pool_allocation_mode}
	PoolAllocationMode *string `field:"optional" json:"poolAllocationMode" yaml:"poolAllocationMode"`
	// Whether public network access is allowed for this server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_account#public_network_access_enabled BatchAccount#public_network_access_enabled}
	PublicNetworkAccessEnabled interface{} `field:"optional" json:"publicNetworkAccessEnabled" yaml:"publicNetworkAccessEnabled"`
	// The Storage Account authentication mode.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_account#storage_account_authentication_mode BatchAccount#storage_account_authentication_mode}
	StorageAccountAuthenticationMode *string `field:"optional" json:"storageAccountAuthenticationMode" yaml:"storageAccountAuthenticationMode"`
	// The Storage Account to use for the Batch Account. If not specified, Azure Batch will manage the storage.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_account#storage_account_id BatchAccount#storage_account_id}
	StorageAccountId *string `field:"optional" json:"storageAccountId" yaml:"storageAccountId"`
	// The User Assigned Identity for the Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_account#storage_account_node_identity BatchAccount#storage_account_node_identity}
	StorageAccountNodeIdentity *string `field:"optional" json:"storageAccountNodeIdentity" yaml:"storageAccountNodeIdentity"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_account#tags BatchAccount#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_account#timeouts BatchAccount#timeouts}
	Timeouts *BatchAccountTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

