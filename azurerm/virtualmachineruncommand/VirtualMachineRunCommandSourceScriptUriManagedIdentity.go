// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualmachineruncommand


type VirtualMachineRunCommandSourceScriptUriManagedIdentity struct {
	// The client ID of the Managed Identity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_run_command#client_id VirtualMachineRunCommand#client_id}
	ClientId *string `field:"optional" json:"clientId" yaml:"clientId"`
	// The object ID of the Managed Identity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_run_command#object_id VirtualMachineRunCommand#object_id}
	ObjectId *string `field:"optional" json:"objectId" yaml:"objectId"`
}

