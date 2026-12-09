// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualmachine


type VirtualMachineBootDiagnostics struct {
	// Whether Boot Diagnostics should be enabled for this Virtual Machine.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#enabled VirtualMachine#enabled}
	Enabled interface{} `field:"required" json:"enabled" yaml:"enabled"`
	// The Storage Account's Blob Endpoint which should hold the Virtual Machine's diagnostic files.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#storage_uri VirtualMachine#storage_uri}
	StorageUri *string `field:"required" json:"storageUri" yaml:"storageUri"`
}

