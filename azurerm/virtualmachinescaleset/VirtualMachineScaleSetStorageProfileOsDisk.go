// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualmachinescaleset


type VirtualMachineScaleSetStorageProfileOsDisk struct {
	// How the Virtual Machine should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#create_option VirtualMachineScaleSet#create_option}
	CreateOption *string `field:"required" json:"createOption" yaml:"createOption"`
	// The caching requirements.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#caching VirtualMachineScaleSet#caching}
	Caching *string `field:"optional" json:"caching" yaml:"caching"`
	// The blob URI for user image.
	//
	// A Virtual Machine Scale Set creates an os disk in the same container as the user image. Updating the osDisk image causes the existing disk to be deleted and a new one created with the new image. If the VM scale set is in Manual upgrade mode then the Virtual Machines are not updated until they have manualUpgrade applied to them. When setting this field `os_type` needs to be specified.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#image VirtualMachineScaleSet#image}
	Image *string `field:"optional" json:"image" yaml:"image"`
	// The type of Managed Disk to create. Value you must be either `Standard_LRS`, `StandardSSD_LRS` or `Premium_LRS`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#managed_disk_type VirtualMachineScaleSet#managed_disk_type}
	ManagedDiskType *string `field:"optional" json:"managedDiskType" yaml:"managedDiskType"`
	// The disk name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#name VirtualMachineScaleSet#name}
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The operating system Type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#os_type VirtualMachineScaleSet#os_type}
	OsType *string `field:"optional" json:"osType" yaml:"osType"`
	// The VHD URI.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#vhd_containers VirtualMachineScaleSet#vhd_containers}
	VhdContainers *[]*string `field:"optional" json:"vhdContainers" yaml:"vhdContainers"`
}

