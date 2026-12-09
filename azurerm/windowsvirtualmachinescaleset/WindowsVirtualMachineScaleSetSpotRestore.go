// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package windowsvirtualmachinescaleset


type WindowsVirtualMachineScaleSetSpotRestore struct {
	// Whether the Spot-Try-Restore feature should be enabled.
	//
	// The Spot-Try-Restore feature will attempt to automatically restore the evicted Spot Virtual Machine Scale Set VM instances opportunistically based on capacity availability and pricing constraints.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine_scale_set#enabled WindowsVirtualMachineScaleSet#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// The length of time that the Virtual Machine Scale Set should attempt to restore the Spot VM instances which have been evicted.
	//
	// The time duration should be between `15` minutes and `120` minutes (inclusive). The time duration should be specified in the ISO 8601 format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine_scale_set#timeout WindowsVirtualMachineScaleSet#timeout}
	Timeout *string `field:"optional" json:"timeout" yaml:"timeout"`
}

