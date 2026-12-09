// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualmachine


type VirtualMachinePlan struct {
	// The name of the image from the marketplace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#name VirtualMachine#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The product of the image from the marketplace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#product VirtualMachine#product}
	Product *string `field:"required" json:"product" yaml:"product"`
	// The publisher of the image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#publisher VirtualMachine#publisher}
	Publisher *string `field:"required" json:"publisher" yaml:"publisher"`
}

