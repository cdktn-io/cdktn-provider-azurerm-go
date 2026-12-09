// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storageblobinventorypolicy


type StorageBlobInventoryPolicyRules struct {
	// The format of the inventory files.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob_inventory_policy#format StorageBlobInventoryPolicy#format}
	Format *string `field:"required" json:"format" yaml:"format"`
	// The name which should be used for this Blob Inventory Policy Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob_inventory_policy#name StorageBlobInventoryPolicy#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The inventory schedule applied by this rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob_inventory_policy#schedule StorageBlobInventoryPolicy#schedule}
	Schedule *string `field:"required" json:"schedule" yaml:"schedule"`
	// A list of fields to be included in the inventory.
	//
	// See the [Azure API reference](https://learn.microsoft.com/rest/api/storagerp/blob-inventory-policies/create-or-update#blobinventorypolicydefinition) for all the supported fields.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob_inventory_policy#schema_fields StorageBlobInventoryPolicy#schema_fields}
	SchemaFields *[]*string `field:"required" json:"schemaFields" yaml:"schemaFields"`
	// The scope of the inventory for this rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob_inventory_policy#scope StorageBlobInventoryPolicy#scope}
	Scope *string `field:"required" json:"scope" yaml:"scope"`
	// The Storage Container name to store the blob inventory files for this rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob_inventory_policy#storage_container_name StorageBlobInventoryPolicy#storage_container_name}
	StorageContainerName *string `field:"required" json:"storageContainerName" yaml:"storageContainerName"`
	// filter block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob_inventory_policy#filter StorageBlobInventoryPolicy#filter}
	Filter *StorageBlobInventoryPolicyRulesFilter `field:"optional" json:"filter" yaml:"filter"`
}

