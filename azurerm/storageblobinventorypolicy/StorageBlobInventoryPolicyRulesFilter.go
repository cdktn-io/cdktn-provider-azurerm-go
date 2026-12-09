// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storageblobinventorypolicy


type StorageBlobInventoryPolicyRulesFilter struct {
	// A set of blob types. The Storage Account with `is_hns_enabled` is `true` doesn't support `pageBlob`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob_inventory_policy#blob_types StorageBlobInventoryPolicy#blob_types}
	BlobTypes *[]*string `field:"required" json:"blobTypes" yaml:"blobTypes"`
	// The number of days in the past to filter blob creation time.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob_inventory_policy#created_within_days StorageBlobInventoryPolicy#created_within_days}
	CreatedWithinDays *float64 `field:"optional" json:"createdWithinDays" yaml:"createdWithinDays"`
	// A set of strings for blob prefixes to be excluded. Maximum of 10 blob prefixes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob_inventory_policy#exclude_prefixes StorageBlobInventoryPolicy#exclude_prefixes}
	ExcludePrefixes *[]*string `field:"optional" json:"excludePrefixes" yaml:"excludePrefixes"`
	// Whether to include blob versions in the blob inventory.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob_inventory_policy#include_blob_versions StorageBlobInventoryPolicy#include_blob_versions}
	IncludeBlobVersions interface{} `field:"optional" json:"includeBlobVersions" yaml:"includeBlobVersions"`
	// Whether to include deleted blobs in the blob inventory.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob_inventory_policy#include_deleted StorageBlobInventoryPolicy#include_deleted}
	IncludeDeleted interface{} `field:"optional" json:"includeDeleted" yaml:"includeDeleted"`
	// Whether to include blob snapshots in the blob inventory.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob_inventory_policy#include_snapshots StorageBlobInventoryPolicy#include_snapshots}
	IncludeSnapshots interface{} `field:"optional" json:"includeSnapshots" yaml:"includeSnapshots"`
	// A set of strings for blob prefixes to be matched.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob_inventory_policy#prefix_match StorageBlobInventoryPolicy#prefix_match}
	PrefixMatch *[]*string `field:"optional" json:"prefixMatch" yaml:"prefixMatch"`
}

