// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualmachinescaleset


type VirtualMachineScaleSetSku struct {
	// The number of Virtual Machines in the scale set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#capacity VirtualMachineScaleSet#capacity}
	Capacity *float64 `field:"required" json:"capacity" yaml:"capacity"`
	// The size of Virtual Machines in a scale set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#name VirtualMachineScaleSet#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The tier of Virtual Machines in a scale set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#tier VirtualMachineScaleSet#tier}
	Tier *string `field:"optional" json:"tier" yaml:"tier"`
}

