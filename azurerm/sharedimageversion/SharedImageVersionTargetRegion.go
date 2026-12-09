// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sharedimageversion


type SharedImageVersionTargetRegion struct {
	// The Azure Region in which this Image Version should exist.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#name SharedImageVersion#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The number of replicas of the Image Version to be created per region.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#regional_replica_count SharedImageVersion#regional_replica_count}
	RegionalReplicaCount *float64 `field:"required" json:"regionalReplicaCount" yaml:"regionalReplicaCount"`
	// The ID of the Disk Encryption Set to encrypt the Image Version in the target region.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#disk_encryption_set_id SharedImageVersion#disk_encryption_set_id}
	DiskEncryptionSetId *string `field:"optional" json:"diskEncryptionSetId" yaml:"diskEncryptionSetId"`
	// Whether this Shared Image Version should be excluded when querying for the `latest` version.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#exclude_from_latest_enabled SharedImageVersion#exclude_from_latest_enabled}
	ExcludeFromLatestEnabled interface{} `field:"optional" json:"excludeFromLatestEnabled" yaml:"excludeFromLatestEnabled"`
	// The Storage Account type for the image version.
	//
	// You can store all of your image version replicas in Zone Redundant Storage by specifying `Standard_ZRS`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#storage_account_type SharedImageVersion#storage_account_type}
	StorageAccountType *string `field:"optional" json:"storageAccountType" yaml:"storageAccountType"`
}

