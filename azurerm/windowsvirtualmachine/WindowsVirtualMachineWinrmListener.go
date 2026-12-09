// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package windowsvirtualmachine


type WindowsVirtualMachineWinrmListener struct {
	// The protocol of listener.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine#protocol WindowsVirtualMachine#protocol}
	Protocol *string `field:"required" json:"protocol" yaml:"protocol"`
	// The Secret URL of a Key Vault Certificate, which must be specified when `protocol` is set to `Https`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/windows_virtual_machine#certificate_url WindowsVirtualMachine#certificate_url}
	CertificateUrl *string `field:"optional" json:"certificateUrl" yaml:"certificateUrl"`
}

