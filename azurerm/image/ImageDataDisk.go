// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package image


type ImageDataDisk struct {
	// The type of Storage Disk to use.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/image#storage_type Image#storage_type}
	StorageType *string `field:"required" json:"storageType" yaml:"storageType"`
	// The URI in Azure storage of the blob that you want to use to create the image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/image#blob_uri Image#blob_uri}
	BlobUri *string `field:"optional" json:"blobUri" yaml:"blobUri"`
	// The caching mode as `ReadWrite`, `ReadOnly`, or `None`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/image#caching Image#caching}
	Caching *string `field:"optional" json:"caching" yaml:"caching"`
	// The ID of the Disk Encryption Set which should be used to encrypt this disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/image#disk_encryption_set_id Image#disk_encryption_set_id}
	DiskEncryptionSetId *string `field:"optional" json:"diskEncryptionSetId" yaml:"diskEncryptionSetId"`
	// The logical unit number of the data disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/image#lun Image#lun}
	Lun *float64 `field:"optional" json:"lun" yaml:"lun"`
	// The ID of the Managed Disk resource that you want to use to create the image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/image#managed_disk_id Image#managed_disk_id}
	ManagedDiskId *string `field:"optional" json:"managedDiskId" yaml:"managedDiskId"`
	// The size of the image to be created. The target size can't be smaller than the source size.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/image#size_gb Image#size_gb}
	SizeGb *float64 `field:"optional" json:"sizeGb" yaml:"sizeGb"`
}

