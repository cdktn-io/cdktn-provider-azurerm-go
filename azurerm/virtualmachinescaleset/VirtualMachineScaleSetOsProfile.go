// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualmachinescaleset


type VirtualMachineScaleSetOsProfile struct {
	// The administrator account name to use for all the instances of Virtual Machines in the scale set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#admin_username VirtualMachineScaleSet#admin_username}
	AdminUsername *string `field:"required" json:"adminUsername" yaml:"adminUsername"`
	// The computer name prefix for all of the Virtual Machines in the scale set.
	//
	// Computer name prefixes must be 1 to 9 characters long for windows images and 1 - 58 for Linux.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#computer_name_prefix VirtualMachineScaleSet#computer_name_prefix}
	ComputerNamePrefix *string `field:"required" json:"computerNamePrefix" yaml:"computerNamePrefix"`
	// The administrator password to use for all the instances of Virtual Machines in a scale set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#admin_password VirtualMachineScaleSet#admin_password}
	AdminPassword *string `field:"optional" json:"adminPassword" yaml:"adminPassword"`
	// The custom data to supply to the machine.
	//
	// On Linux-based systems, this can be used as a cloud-init script. On other systems, this will be copied as a file on disk. Internally, Terraform will base64 encode this value before sending it to the API. The maximum length of the binary array is 65535 bytes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#custom_data VirtualMachineScaleSet#custom_data}
	CustomData *string `field:"optional" json:"customData" yaml:"customData"`
}

