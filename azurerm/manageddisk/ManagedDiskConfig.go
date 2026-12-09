// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package manageddisk

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ManagedDiskConfig struct {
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
	// The method to use when creating the Managed Disk.
	//
	// * `ImportSecure` - Securely import a VHD file in to the Managed Disk (VHD specified with `source_uri`). * `Empty` - Create an empty Managed Disk. * `Copy` - Copy an existing Managed Disk or snapshot (specified with `source_resource_id`). * `FromImage` - Copy a Platform Image (specified with `image_reference_id`) * `Restore` - Set by Azure Backup or Site Recovery on a restored disk (specified with `source_resource_id`). * `Upload` - Upload a VHD disk with the help of SAS URL (to be used with `upload_size_bytes`).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#create_option ManagedDisk#create_option}
	CreateOption *string `field:"required" json:"createOption" yaml:"createOption"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#location ManagedDisk#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Managed Disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#name ManagedDisk#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#resource_group_name ManagedDisk#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The type of storage to use for the Managed Disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#storage_account_type ManagedDisk#storage_account_type}
	StorageAccountType *string `field:"required" json:"storageAccountType" yaml:"storageAccountType"`
	// The ID of the Disk Access resource for using Private Endpoints on disks.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#disk_access_id ManagedDisk#disk_access_id}
	DiskAccessId *string `field:"optional" json:"diskAccessId" yaml:"diskAccessId"`
	// The ID of a Disk Encryption Set which should be used to encrypt this Managed Disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#disk_encryption_set_id ManagedDisk#disk_encryption_set_id}
	DiskEncryptionSetId *string `field:"optional" json:"diskEncryptionSetId" yaml:"diskEncryptionSetId"`
	// The number of IOPS allowed across all VMs mounting the shared disk as read-only;
	//
	// only settable for UltraSSD disks and PremiumV2 disks with shared disk enabled. One operation can transfer between 4k and 256k bytes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#disk_iops_read_only ManagedDisk#disk_iops_read_only}
	DiskIopsReadOnly *float64 `field:"optional" json:"diskIopsReadOnly" yaml:"diskIopsReadOnly"`
	// The number of IOPS allowed for this disk;
	//
	// only settable for UltraSSD disks and PremiumV2 disks. One operation can transfer between 4k and 256k bytes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#disk_iops_read_write ManagedDisk#disk_iops_read_write}
	DiskIopsReadWrite *float64 `field:"optional" json:"diskIopsReadWrite" yaml:"diskIopsReadWrite"`
	// The bandwidth allowed across all VMs mounting the shared disk as read-only;
	//
	// only settable for UltraSSD disks and PremiumV2 disks with shared disk enabled. MBps means millions of bytes per second.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#disk_mbps_read_only ManagedDisk#disk_mbps_read_only}
	DiskMbpsReadOnly *float64 `field:"optional" json:"diskMbpsReadOnly" yaml:"diskMbpsReadOnly"`
	// The bandwidth allowed for this disk;
	//
	// only settable for UltraSSD disks and PremiumV2 disks. MBps means millions of bytes per second.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#disk_mbps_read_write ManagedDisk#disk_mbps_read_write}
	DiskMbpsReadWrite *float64 `field:"optional" json:"diskMbpsReadWrite" yaml:"diskMbpsReadWrite"`
	// (Optional, Required for a new Managed Disk) Specifies the size of the Managed Disk to create in gigabytes.
	//
	// If `create_option` is `Copy` or `FromImage`, then the value must be equal to or greater than the source's size. The size can only be increased.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#disk_size_gb ManagedDisk#disk_size_gb}
	DiskSizeGb *float64 `field:"optional" json:"diskSizeGb" yaml:"diskSizeGb"`
	// The Edge Zone within the Azure Region to deploy to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#edge_zone ManagedDisk#edge_zone}
	EdgeZone *string `field:"optional" json:"edgeZone" yaml:"edgeZone"`
	// encryption_settings block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#encryption_settings ManagedDisk#encryption_settings}
	EncryptionSettings *ManagedDiskEncryptionSettings `field:"optional" json:"encryptionSettings" yaml:"encryptionSettings"`
	// ID of a Gallery Image Version to copy when `create_option` is `FromImage`.
	//
	// This field cannot be specified if image_reference_id is specified.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#gallery_image_reference_id ManagedDisk#gallery_image_reference_id}
	GalleryImageReferenceId *string `field:"optional" json:"galleryImageReferenceId" yaml:"galleryImageReferenceId"`
	// The HyperV Generation of the Disk when the source of an `Import` or `Copy` operation targets a source that contains an operating system.
	//
	// For `ImportSecure` it must be set to `V2`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#hyper_v_generation ManagedDisk#hyper_v_generation}
	HyperVGeneration *string `field:"optional" json:"hyperVGeneration" yaml:"hyperVGeneration"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#id ManagedDisk#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// ID of an existing platform/marketplace disk image to copy when `create_option` is `FromImage`.
	//
	// This field cannot be specified if gallery_image_reference_id is specified.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#image_reference_id ManagedDisk#image_reference_id}
	ImageReferenceId *string `field:"optional" json:"imageReferenceId" yaml:"imageReferenceId"`
	// Logical Sector Size.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#logical_sector_size ManagedDisk#logical_sector_size}
	LogicalSectorSize *float64 `field:"optional" json:"logicalSectorSize" yaml:"logicalSectorSize"`
	// The maximum number of VMs that can attach to the disk at the same time.
	//
	// Value greater than one indicates a disk that can be mounted on multiple VMs at the same time.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#max_shares ManagedDisk#max_shares}
	MaxShares *float64 `field:"optional" json:"maxShares" yaml:"maxShares"`
	// Policy for accessing the disk via network.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#network_access_policy ManagedDisk#network_access_policy}
	NetworkAccessPolicy *string `field:"optional" json:"networkAccessPolicy" yaml:"networkAccessPolicy"`
	// Whether On-Demand Bursting is enabled for the Managed Disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#on_demand_bursting_enabled ManagedDisk#on_demand_bursting_enabled}
	OnDemandBurstingEnabled interface{} `field:"optional" json:"onDemandBurstingEnabled" yaml:"onDemandBurstingEnabled"`
	// Whether this Managed Disk should be optimized for frequent disk attachments (where a disk is attached/detached more than 5 times in a day).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#optimized_frequent_attach_enabled ManagedDisk#optimized_frequent_attach_enabled}
	OptimizedFrequentAttachEnabled interface{} `field:"optional" json:"optimizedFrequentAttachEnabled" yaml:"optimizedFrequentAttachEnabled"`
	// A value when the source of an `Import`, `ImportSecure` or `Copy` operation targets a source that contains an operating system.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#os_type ManagedDisk#os_type}
	OsType *string `field:"optional" json:"osType" yaml:"osType"`
	// Whether Performance Plus is enabled for this Managed Disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#performance_plus_enabled ManagedDisk#performance_plus_enabled}
	PerformancePlusEnabled interface{} `field:"optional" json:"performancePlusEnabled" yaml:"performancePlusEnabled"`
	// Whether it is allowed to access the disk via public network.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#public_network_access_enabled ManagedDisk#public_network_access_enabled}
	PublicNetworkAccessEnabled interface{} `field:"optional" json:"publicNetworkAccessEnabled" yaml:"publicNetworkAccessEnabled"`
	// The ID of the Disk Encryption Set which should be used to Encrypt this OS Disk when the Virtual Machine is a Confidential VM.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#secure_vm_disk_encryption_set_id ManagedDisk#secure_vm_disk_encryption_set_id}
	SecureVmDiskEncryptionSetId *string `field:"optional" json:"secureVmDiskEncryptionSetId" yaml:"secureVmDiskEncryptionSetId"`
	// Security Type of the Managed Disk when it is used for a Confidential VM.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#security_type ManagedDisk#security_type}
	SecurityType *string `field:"optional" json:"securityType" yaml:"securityType"`
	// The ID of an existing Managed Disk or Snapshot to copy when `create_option` is `Copy` or the recovery point to restore when `create_option` is `Restore`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#source_resource_id ManagedDisk#source_resource_id}
	SourceResourceId *string `field:"optional" json:"sourceResourceId" yaml:"sourceResourceId"`
	// URI to a valid VHD file to be used when `create_option` is `Import` or `ImportSecure`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#source_uri ManagedDisk#source_uri}
	SourceUri *string `field:"optional" json:"sourceUri" yaml:"sourceUri"`
	// The ID of the Storage Account where the `source_uri` is located.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#storage_account_id ManagedDisk#storage_account_id}
	StorageAccountId *string `field:"optional" json:"storageAccountId" yaml:"storageAccountId"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#tags ManagedDisk#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// The disk performance tier to use. This feature is currently supported only for premium SSDs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#tier ManagedDisk#tier}
	Tier *string `field:"optional" json:"tier" yaml:"tier"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#timeouts ManagedDisk#timeouts}
	Timeouts *ManagedDiskTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// Whether Trusted Launch is enabled for the Managed Disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#trusted_launch_enabled ManagedDisk#trusted_launch_enabled}
	TrustedLaunchEnabled interface{} `field:"optional" json:"trustedLaunchEnabled" yaml:"trustedLaunchEnabled"`
	// The size of the Managed Disk to create in bytes.
	//
	// Source disk size could be calculated with `ls -l` or `wc -c`. More information can be found at [Copy a Managed Disk](https://learn.microsoft.com/azure/virtual-machines/linux/disks-upload-vhd-to-managed-disk-cli#copy-a-managed-disk).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#upload_size_bytes ManagedDisk#upload_size_bytes}
	UploadSizeBytes *float64 `field:"optional" json:"uploadSizeBytes" yaml:"uploadSizeBytes"`
	// The availability zone to deploy to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_disk#zone ManagedDisk#zone}
	Zone *string `field:"optional" json:"zone" yaml:"zone"`
}

