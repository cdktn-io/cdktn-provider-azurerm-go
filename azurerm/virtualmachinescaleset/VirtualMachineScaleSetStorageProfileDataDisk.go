// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualmachinescaleset


type VirtualMachineScaleSetStorageProfileDataDisk struct {
	// How the data disk should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#create_option VirtualMachineScaleSet#create_option}
	CreateOption *string `field:"required" json:"createOption" yaml:"createOption"`
	// The Logical Unit Number of the disk in each Virtual Machine in the scale set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#lun VirtualMachineScaleSet#lun}
	Lun *float64 `field:"required" json:"lun" yaml:"lun"`
	// The caching requirements.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#caching VirtualMachineScaleSet#caching}
	Caching *string `field:"optional" json:"caching" yaml:"caching"`
	// The size of the disk in GB. This element is required when creating an empty disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#disk_size_gb VirtualMachineScaleSet#disk_size_gb}
	DiskSizeGb *float64 `field:"optional" json:"diskSizeGb" yaml:"diskSizeGb"`
	// The type of Managed Disk to create.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#managed_disk_type VirtualMachineScaleSet#managed_disk_type}
	ManagedDiskType *string `field:"optional" json:"managedDiskType" yaml:"managedDiskType"`
}

