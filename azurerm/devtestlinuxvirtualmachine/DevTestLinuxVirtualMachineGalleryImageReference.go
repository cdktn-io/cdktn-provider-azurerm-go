// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package devtestlinuxvirtualmachine


type DevTestLinuxVirtualMachineGalleryImageReference struct {
	// The Offer of the Gallery Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_linux_virtual_machine#offer DevTestLinuxVirtualMachine#offer}
	Offer *string `field:"required" json:"offer" yaml:"offer"`
	// The Publisher of the Gallery Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_linux_virtual_machine#publisher DevTestLinuxVirtualMachine#publisher}
	Publisher *string `field:"required" json:"publisher" yaml:"publisher"`
	// The SKU of the Gallery Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_linux_virtual_machine#sku DevTestLinuxVirtualMachine#sku}
	Sku *string `field:"required" json:"sku" yaml:"sku"`
	// The Version of the Gallery Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_linux_virtual_machine#version DevTestLinuxVirtualMachine#version}
	Version *string `field:"required" json:"version" yaml:"version"`
}

