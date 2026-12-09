// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package batchpool


type BatchPoolDataDisks struct {
	// The initial disk size in GB when creating new data disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#disk_size_gb BatchPool#disk_size_gb}
	DiskSizeGb *float64 `field:"required" json:"diskSizeGb" yaml:"diskSizeGb"`
	// The LUN is used to uniquely identify each data disk.
	//
	// If attaching multiple disks, each should have a distinct LUN.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#lun BatchPool#lun}
	Lun *float64 `field:"required" json:"lun" yaml:"lun"`
	// The caching mode of the data disk.
	//
	// `none` - The caching mode for the disk is not enabled. `readOnly` - The caching mode for the disk is read only. `readWrite` - The caching mode for the disk is read and write. For information about the caching options see: <https://blogs.msdn.microsoft.com/windowsazurestorage/2012/06/27/exploring-windows-azure-drives-disks-and-images/>.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#caching BatchPool#caching}
	Caching *string `field:"optional" json:"caching" yaml:"caching"`
	// The Storage Account type to be used for the data disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#storage_account_type BatchPool#storage_account_type}
	StorageAccountType *string `field:"optional" json:"storageAccountType" yaml:"storageAccountType"`
}

