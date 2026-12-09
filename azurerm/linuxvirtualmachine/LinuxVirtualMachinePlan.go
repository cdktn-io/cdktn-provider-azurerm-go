// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package linuxvirtualmachine


type LinuxVirtualMachinePlan struct {
	// The name of the Marketplace Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/linux_virtual_machine#name LinuxVirtualMachine#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The product of the Marketplace Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/linux_virtual_machine#product LinuxVirtualMachine#product}
	Product *string `field:"required" json:"product" yaml:"product"`
	// The publisher of the Marketplace Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/linux_virtual_machine#publisher LinuxVirtualMachine#publisher}
	Publisher *string `field:"required" json:"publisher" yaml:"publisher"`
}

