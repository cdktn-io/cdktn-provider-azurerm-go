// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package orchestratedvirtualmachinescaleset


type OrchestratedVirtualMachineScaleSetPriorityMix struct {
	// The base number of VMs of `Regular` priority that will be created before any VMs of priority `Spot` are created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/orchestrated_virtual_machine_scale_set#base_regular_count OrchestratedVirtualMachineScaleSet#base_regular_count}
	BaseRegularCount *float64 `field:"optional" json:"baseRegularCount" yaml:"baseRegularCount"`
	// The desired percentage of VM instances that are of `Regular` priority after the base count has been reached.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/orchestrated_virtual_machine_scale_set#regular_percentage_above_base OrchestratedVirtualMachineScaleSet#regular_percentage_above_base}
	RegularPercentageAboveBase *float64 `field:"optional" json:"regularPercentageAboveBase" yaml:"regularPercentageAboveBase"`
}

