// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package linuxvirtualmachine


type LinuxVirtualMachineOsImageNotification struct {
	// Length of time a notification to be sent to the VM on the instance metadata server till the VM gets OS upgraded.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/linux_virtual_machine#timeout LinuxVirtualMachine#timeout}
	Timeout *string `field:"optional" json:"timeout" yaml:"timeout"`
}

