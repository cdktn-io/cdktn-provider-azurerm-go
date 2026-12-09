// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storagemanagementpolicy


type StorageManagementPolicyRuleActionsBaseBlob struct {
	// Whether a blob should automatically be tiered from cool back to hot if it's accessed again after being tiered to cool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#auto_tier_to_hot_from_cool_enabled StorageManagementPolicy#auto_tier_to_hot_from_cool_enabled}
	AutoTierToHotFromCoolEnabled interface{} `field:"optional" json:"autoTierToHotFromCoolEnabled" yaml:"autoTierToHotFromCoolEnabled"`
	// The age in days after creation to delete the blob.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#delete_after_days_since_creation_greater_than StorageManagementPolicy#delete_after_days_since_creation_greater_than}
	DeleteAfterDaysSinceCreationGreaterThan *float64 `field:"optional" json:"deleteAfterDaysSinceCreationGreaterThan" yaml:"deleteAfterDaysSinceCreationGreaterThan"`
	// The age in days after last access time to delete the blob.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#delete_after_days_since_last_access_time_greater_than StorageManagementPolicy#delete_after_days_since_last_access_time_greater_than}
	DeleteAfterDaysSinceLastAccessTimeGreaterThan *float64 `field:"optional" json:"deleteAfterDaysSinceLastAccessTimeGreaterThan" yaml:"deleteAfterDaysSinceLastAccessTimeGreaterThan"`
	// The age in days after last modification to delete the blob.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#delete_after_days_since_modification_greater_than StorageManagementPolicy#delete_after_days_since_modification_greater_than}
	DeleteAfterDaysSinceModificationGreaterThan *float64 `field:"optional" json:"deleteAfterDaysSinceModificationGreaterThan" yaml:"deleteAfterDaysSinceModificationGreaterThan"`
	// The age in days after creation to archive storage. Supports blob currently at Hot or Cool tier.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#tier_to_archive_after_days_since_creation_greater_than StorageManagementPolicy#tier_to_archive_after_days_since_creation_greater_than}
	TierToArchiveAfterDaysSinceCreationGreaterThan *float64 `field:"optional" json:"tierToArchiveAfterDaysSinceCreationGreaterThan" yaml:"tierToArchiveAfterDaysSinceCreationGreaterThan"`
	// The age in days after last access time to tier blobs to archive storage.
	//
	// Supports blob currently at Hot or Cool tier.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#tier_to_archive_after_days_since_last_access_time_greater_than StorageManagementPolicy#tier_to_archive_after_days_since_last_access_time_greater_than}
	TierToArchiveAfterDaysSinceLastAccessTimeGreaterThan *float64 `field:"optional" json:"tierToArchiveAfterDaysSinceLastAccessTimeGreaterThan" yaml:"tierToArchiveAfterDaysSinceLastAccessTimeGreaterThan"`
	// The age in days after last tier change to the blobs to skip to be archived.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#tier_to_archive_after_days_since_last_tier_change_greater_than StorageManagementPolicy#tier_to_archive_after_days_since_last_tier_change_greater_than}
	TierToArchiveAfterDaysSinceLastTierChangeGreaterThan *float64 `field:"optional" json:"tierToArchiveAfterDaysSinceLastTierChangeGreaterThan" yaml:"tierToArchiveAfterDaysSinceLastTierChangeGreaterThan"`
	// The age in days after last modification to tier blobs to archive storage.
	//
	// Supports blob currently at Hot or Cool tier.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#tier_to_archive_after_days_since_modification_greater_than StorageManagementPolicy#tier_to_archive_after_days_since_modification_greater_than}
	TierToArchiveAfterDaysSinceModificationGreaterThan *float64 `field:"optional" json:"tierToArchiveAfterDaysSinceModificationGreaterThan" yaml:"tierToArchiveAfterDaysSinceModificationGreaterThan"`
	// The age in days after creation to cold storage. Supports blob currently at Hot tier.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#tier_to_cold_after_days_since_creation_greater_than StorageManagementPolicy#tier_to_cold_after_days_since_creation_greater_than}
	TierToColdAfterDaysSinceCreationGreaterThan *float64 `field:"optional" json:"tierToColdAfterDaysSinceCreationGreaterThan" yaml:"tierToColdAfterDaysSinceCreationGreaterThan"`
	// The age in days after last access time to tier blobs to cold storage.
	//
	// Supports blob currently at Hot tier.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#tier_to_cold_after_days_since_last_access_time_greater_than StorageManagementPolicy#tier_to_cold_after_days_since_last_access_time_greater_than}
	TierToColdAfterDaysSinceLastAccessTimeGreaterThan *float64 `field:"optional" json:"tierToColdAfterDaysSinceLastAccessTimeGreaterThan" yaml:"tierToColdAfterDaysSinceLastAccessTimeGreaterThan"`
	// The age in days after last modification to tier blobs to cold storage. Supports blob currently at Hot tier.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#tier_to_cold_after_days_since_modification_greater_than StorageManagementPolicy#tier_to_cold_after_days_since_modification_greater_than}
	TierToColdAfterDaysSinceModificationGreaterThan *float64 `field:"optional" json:"tierToColdAfterDaysSinceModificationGreaterThan" yaml:"tierToColdAfterDaysSinceModificationGreaterThan"`
	// The age in days after creation to cool storage. Supports blob currently at Hot tier.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#tier_to_cool_after_days_since_creation_greater_than StorageManagementPolicy#tier_to_cool_after_days_since_creation_greater_than}
	TierToCoolAfterDaysSinceCreationGreaterThan *float64 `field:"optional" json:"tierToCoolAfterDaysSinceCreationGreaterThan" yaml:"tierToCoolAfterDaysSinceCreationGreaterThan"`
	// The age in days after last access time to tier blobs to cool storage.
	//
	// Supports blob currently at Hot tier.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#tier_to_cool_after_days_since_last_access_time_greater_than StorageManagementPolicy#tier_to_cool_after_days_since_last_access_time_greater_than}
	TierToCoolAfterDaysSinceLastAccessTimeGreaterThan *float64 `field:"optional" json:"tierToCoolAfterDaysSinceLastAccessTimeGreaterThan" yaml:"tierToCoolAfterDaysSinceLastAccessTimeGreaterThan"`
	// The age in days after last modification to tier blobs to cool storage. Supports blob currently at Hot tier.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#tier_to_cool_after_days_since_modification_greater_than StorageManagementPolicy#tier_to_cool_after_days_since_modification_greater_than}
	TierToCoolAfterDaysSinceModificationGreaterThan *float64 `field:"optional" json:"tierToCoolAfterDaysSinceModificationGreaterThan" yaml:"tierToCoolAfterDaysSinceModificationGreaterThan"`
}

