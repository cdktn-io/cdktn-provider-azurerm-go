// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package windowsvirtualmachine


type WindowsVirtualMachineSourceImageReference struct {
	// The offer of the image used to create the Virtual Machines.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine#offer WindowsVirtualMachine#offer}
	Offer *string `field:"required" json:"offer" yaml:"offer"`
	// The publisher of the image used to create the Virtual Machines.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine#publisher WindowsVirtualMachine#publisher}
	Publisher *string `field:"required" json:"publisher" yaml:"publisher"`
	// The SKU of the image used to create the Virtual Machines.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine#sku WindowsVirtualMachine#sku}
	Sku *string `field:"required" json:"sku" yaml:"sku"`
	// The version of the image used to create the Virtual Machines.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine#version WindowsVirtualMachine#version}
	Version *string `field:"required" json:"version" yaml:"version"`
}

