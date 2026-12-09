// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package windowsvirtualmachine


type WindowsVirtualMachineTerminationNotification struct {
	// Whether the termination notification should be enabled on this Virtual Machine.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine#enabled WindowsVirtualMachine#enabled}
	Enabled interface{} `field:"required" json:"enabled" yaml:"enabled"`
	// Length of time (in minutes, between `5` and `15`) a notification to be sent to the VM on the instance metadata server till the VM gets deleted.
	//
	// The time duration should be specified in ISO 8601 format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine#timeout WindowsVirtualMachine#timeout}
	Timeout *string `field:"optional" json:"timeout" yaml:"timeout"`
}

