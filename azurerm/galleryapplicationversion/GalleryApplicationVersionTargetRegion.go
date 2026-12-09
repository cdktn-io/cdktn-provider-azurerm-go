// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package galleryapplicationversion


type GalleryApplicationVersionTargetRegion struct {
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#name GalleryApplicationVersion#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The number of replicas of the Gallery Application Version to be created per region.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#regional_replica_count GalleryApplicationVersion#regional_replica_count}
	RegionalReplicaCount *float64 `field:"required" json:"regionalReplicaCount" yaml:"regionalReplicaCount"`
	// Whether this Gallery Application Version should be excluded from the `latest` filter.
	//
	// If set to `true`, this Gallery Application Version won't be returned for the `latest` version.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#exclude_from_latest GalleryApplicationVersion#exclude_from_latest}
	ExcludeFromLatest interface{} `field:"optional" json:"excludeFromLatest" yaml:"excludeFromLatest"`
	// The Storage Account type for the Gallery Application Version.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#storage_account_type GalleryApplicationVersion#storage_account_type}
	StorageAccountType *string `field:"optional" json:"storageAccountType" yaml:"storageAccountType"`
}

