// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package windowsvirtualmachine


type WindowsVirtualMachineOsImageNotification struct {
	// Length of time a notification to be sent to the VM on the instance metadata server till the VM gets OS upgraded.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine#timeout WindowsVirtualMachine#timeout}
	Timeout *string `field:"optional" json:"timeout" yaml:"timeout"`
}

