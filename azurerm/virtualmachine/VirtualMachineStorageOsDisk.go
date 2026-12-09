// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualmachine


type VirtualMachineStorageOsDisk struct {
	// How the OS Disk should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#create_option VirtualMachine#create_option}
	CreateOption *string `field:"required" json:"createOption" yaml:"createOption"`
	// The name of the OS Disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#name VirtualMachine#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The caching requirements for the OS Disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#caching VirtualMachine#caching}
	Caching *string `field:"optional" json:"caching" yaml:"caching"`
	// The size of the OS Disk in gigabytes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#disk_size_gb VirtualMachine#disk_size_gb}
	DiskSizeGb *float64 `field:"optional" json:"diskSizeGb" yaml:"diskSizeGb"`
	// The Image URI in the format `publisherName:offer:skus:version`.
	//
	// This field can also specify the [VHD URI](https://learn.microsoft.com/azure/virtual-machines/linux/tutorial-custom-images) of a custom VM image to clone. When cloning a Custom (Unmanaged) Disk Image the `os_type` field must be set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#image_uri VirtualMachine#image_uri}
	ImageUri *string `field:"optional" json:"imageUri" yaml:"imageUri"`
	// The ID of an existing Managed Disk which should be attached as the OS Disk of this Virtual Machine.
	//
	// If this is set then the `create_option` must be set to `Attach`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#managed_disk_id VirtualMachine#managed_disk_id}
	ManagedDiskId *string `field:"optional" json:"managedDiskId" yaml:"managedDiskId"`
	// The type of Managed Disk which should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#managed_disk_type VirtualMachine#managed_disk_type}
	ManagedDiskType *string `field:"optional" json:"managedDiskType" yaml:"managedDiskType"`
	// The Operating System on the OS Disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#os_type VirtualMachine#os_type}
	OsType *string `field:"optional" json:"osType" yaml:"osType"`
	// The URI of the VHD file backing this Unmanaged OS Disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#vhd_uri VirtualMachine#vhd_uri}
	VhdUri *string `field:"optional" json:"vhdUri" yaml:"vhdUri"`
	// Whether Write Accelerator is enabled on the disk.
	//
	// This can only be enabled on `Premium_LRS` Managed Disks with no caching and [M-Series VMs](https://learn.microsoft.com/azure/virtual-machines/workloads/sap/how-to-enable-write-accelerator).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#write_accelerator_enabled VirtualMachine#write_accelerator_enabled}
	WriteAcceleratorEnabled interface{} `field:"optional" json:"writeAcceleratorEnabled" yaml:"writeAcceleratorEnabled"`
}

