// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storagetableentity

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type StorageTableEntityConfig struct {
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
	// A map of key/value pairs that describe the entity to be inserted/merged in to the Storage Table.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_table_entity#entity StorageTableEntity#entity}
	Entity *map[string]*string `field:"required" json:"entity" yaml:"entity"`
	// The key for the partition where the entity will be inserted/merged.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_table_entity#partition_key StorageTableEntity#partition_key}
	PartitionKey *string `field:"required" json:"partitionKey" yaml:"partitionKey"`
	// The key for the row where the entity will be inserted/merged.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_table_entity#row_key StorageTableEntity#row_key}
	RowKey *string `field:"required" json:"rowKey" yaml:"rowKey"`
	// The ID of the Storage Table in which this entity will be placed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_table_entity#storage_table_id StorageTableEntity#storage_table_id}
	StorageTableId *string `field:"required" json:"storageTableId" yaml:"storageTableId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_table_entity#id StorageTableEntity#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_table_entity#timeouts StorageTableEntity#timeouts}
	Timeouts *StorageTableEntityTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

