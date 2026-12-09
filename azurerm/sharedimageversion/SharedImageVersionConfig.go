// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sharedimageversion

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type SharedImageVersionConfig struct {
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
	// The name of the Shared Image Gallery in which the Shared Image exists.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#gallery_name SharedImageVersion#gallery_name}
	GalleryName *string `field:"required" json:"galleryName" yaml:"galleryName"`
	// The name of the Shared Image within the Shared Image Gallery in which this Version should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#image_name SharedImageVersion#image_name}
	ImageName *string `field:"required" json:"imageName" yaml:"imageName"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#location SharedImageVersion#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The version number for this Image Version, such as `1.0.0`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#name SharedImageVersion#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#resource_group_name SharedImageVersion#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// target_region block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#target_region SharedImageVersion#target_region}
	TargetRegion interface{} `field:"required" json:"targetRegion" yaml:"targetRegion"`
	// URI of the Azure Storage Blob used to create the Image Version.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#blob_uri SharedImageVersion#blob_uri}
	BlobUri *string `field:"optional" json:"blobUri" yaml:"blobUri"`
	// Whether this Shared Image Version can be deleted from the Azure Regions this is replicated to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#deletion_of_replicated_locations_enabled SharedImageVersion#deletion_of_replicated_locations_enabled}
	DeletionOfReplicatedLocationsEnabled interface{} `field:"optional" json:"deletionOfReplicatedLocationsEnabled" yaml:"deletionOfReplicatedLocationsEnabled"`
	// The end of life date in RFC3339 format of the Image Version.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#end_of_life_date SharedImageVersion#end_of_life_date}
	EndOfLifeDate *string `field:"optional" json:"endOfLifeDate" yaml:"endOfLifeDate"`
	// Whether this Image Version should be excluded from the `latest` filter.
	//
	// If set to `true` this Image Version won't be returned for the `latest` version.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#exclude_from_latest SharedImageVersion#exclude_from_latest}
	ExcludeFromLatest interface{} `field:"optional" json:"excludeFromLatest" yaml:"excludeFromLatest"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#id SharedImageVersion#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The ID of the Managed Image or Virtual Machine ID which should be used for this Shared Image Version.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#managed_image_id SharedImageVersion#managed_image_id}
	ManagedImageId *string `field:"optional" json:"managedImageId" yaml:"managedImageId"`
	// The ID of the OS disk snapshot which should be used for this Shared Image Version.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#os_disk_snapshot_id SharedImageVersion#os_disk_snapshot_id}
	OsDiskSnapshotId *string `field:"optional" json:"osDiskSnapshotId" yaml:"osDiskSnapshotId"`
	// Mode to be used for replication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#replication_mode SharedImageVersion#replication_mode}
	ReplicationMode *string `field:"optional" json:"replicationMode" yaml:"replicationMode"`
	// The ID of the Storage Account where the Blob exists.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#storage_account_id SharedImageVersion#storage_account_id}
	StorageAccountId *string `field:"optional" json:"storageAccountId" yaml:"storageAccountId"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#tags SharedImageVersion#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#timeouts SharedImageVersion#timeouts}
	Timeouts *SharedImageVersionTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// uefi block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#uefi SharedImageVersion#uefi}
	Uefi *SharedImageVersionUefi `field:"optional" json:"uefi" yaml:"uefi"`
}

