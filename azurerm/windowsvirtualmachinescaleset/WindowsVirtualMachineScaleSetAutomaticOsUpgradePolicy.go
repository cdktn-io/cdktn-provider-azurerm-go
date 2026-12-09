// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package windowsvirtualmachinescaleset


type WindowsVirtualMachineScaleSetAutomaticOsUpgradePolicy struct {
	// Whether to automatically apply OS upgrades in a rolling fashion when a newer version of the OS image becomes available.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine_scale_set#automatic_os_upgrade_enabled WindowsVirtualMachineScaleSet#automatic_os_upgrade_enabled}
	AutomaticOsUpgradeEnabled interface{} `field:"required" json:"automaticOsUpgradeEnabled" yaml:"automaticOsUpgradeEnabled"`
	// Whether automatic rollbacks are enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine_scale_set#automatic_rollback_enabled WindowsVirtualMachineScaleSet#automatic_rollback_enabled}
	AutomaticRollbackEnabled interface{} `field:"required" json:"automaticRollbackEnabled" yaml:"automaticRollbackEnabled"`
}

