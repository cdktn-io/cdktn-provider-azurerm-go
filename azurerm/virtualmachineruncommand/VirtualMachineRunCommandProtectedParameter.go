// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualmachineruncommand


type VirtualMachineRunCommandProtectedParameter struct {
	// The run parameter name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_run_command#name VirtualMachineRunCommand#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The run parameter value.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_run_command#value VirtualMachineRunCommand#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

