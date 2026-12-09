// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualmachinescaleset


type VirtualMachineScaleSetRollingUpgradePolicy struct {
	// The maximum percent of total Virtual Machine instances that will be upgraded simultaneously by the rolling upgrade in one batch.
	//
	// As this is a maximum, unhealthy instances in previous or future batches can cause the percentage of instances in a batch to decrease to ensure higher reliability.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#max_batch_instance_percent VirtualMachineScaleSet#max_batch_instance_percent}
	MaxBatchInstancePercent *float64 `field:"optional" json:"maxBatchInstancePercent" yaml:"maxBatchInstancePercent"`
	// The maximum percentage of the total Virtual Machine instances in the scale set that can be simultaneously unhealthy, either as a result of being upgraded, or by being found in an unhealthy state by the Virtual Machine health checks before the rolling upgrade aborts.
	//
	// This constraint will be checked before starting any batch.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#max_unhealthy_instance_percent VirtualMachineScaleSet#max_unhealthy_instance_percent}
	MaxUnhealthyInstancePercent *float64 `field:"optional" json:"maxUnhealthyInstancePercent" yaml:"maxUnhealthyInstancePercent"`
	// The maximum percentage of upgraded Virtual Machine instances that can be found to be in an unhealthy state.
	//
	// This check will happen after each batch is upgraded. If this percentage is ever exceeded, the rolling update aborts.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#max_unhealthy_upgraded_instance_percent VirtualMachineScaleSet#max_unhealthy_upgraded_instance_percent}
	MaxUnhealthyUpgradedInstancePercent *float64 `field:"optional" json:"maxUnhealthyUpgradedInstancePercent" yaml:"maxUnhealthyUpgradedInstancePercent"`
	// The wait time between completing the update for all Virtual Machines in one batch and starting the next batch.
	//
	// The time duration should be specified in ISO 8601 format for duration (<https://en.wikipedia.org/wiki/ISO_8601#Durations>).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#pause_time_between_batches VirtualMachineScaleSet#pause_time_between_batches}
	PauseTimeBetweenBatches *string `field:"optional" json:"pauseTimeBetweenBatches" yaml:"pauseTimeBetweenBatches"`
}

