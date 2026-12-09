// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package windowsvirtualmachine


type WindowsVirtualMachineSecretCertificate struct {
	// The certificate store on the Virtual Machine where the certificate should be added.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine#store WindowsVirtualMachine#store}
	Store *string `field:"required" json:"store" yaml:"store"`
	// The Secret URL of a Key Vault Certificate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine#url WindowsVirtualMachine#url}
	Url *string `field:"required" json:"url" yaml:"url"`
}

