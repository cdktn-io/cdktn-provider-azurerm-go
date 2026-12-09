// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualmachinescaleset


type VirtualMachineScaleSetBootDiagnostics struct {
	// Blob endpoint for the Storage Account to hold the Virtual Machine's diagnostic files.
	//
	// This must be the root of a Storage Account, and not a Storage Container.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#storage_uri VirtualMachineScaleSet#storage_uri}
	StorageUri *string `field:"required" json:"storageUri" yaml:"storageUri"`
	// Whether to enable boot diagnostics for the Virtual Machine.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#enabled VirtualMachineScaleSet#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
}

