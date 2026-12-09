// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualmachine


type VirtualMachineStorageImageReference struct {
	// The ID of the Custom Image which the Virtual Machine should be created from.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#id VirtualMachine#id}
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The offer of the image used to create the Virtual Machine.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#offer VirtualMachine#offer}
	Offer *string `field:"optional" json:"offer" yaml:"offer"`
	// The publisher of the image used to create the Virtual Machine.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#publisher VirtualMachine#publisher}
	Publisher *string `field:"optional" json:"publisher" yaml:"publisher"`
	// The SKU of the image used to create the Virtual Machine.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#sku VirtualMachine#sku}
	Sku *string `field:"optional" json:"sku" yaml:"sku"`
	// The version of the image used to create the Virtual Machine.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#version VirtualMachine#version}
	Version *string `field:"optional" json:"version" yaml:"version"`
}

