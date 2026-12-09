// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualmachine


type VirtualMachineOsProfileWindowsConfigWinrm struct {
	// The protocol of the listener.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#protocol VirtualMachine#protocol}
	Protocol *string `field:"required" json:"protocol" yaml:"protocol"`
	// The ID of the Key Vault Secret which contains the encrypted Certificate which should be installed on the Virtual Machine.
	//
	// This certificate must also be specified in the `vault_certificates` block within the `os_profile_secrets` block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#certificate_url VirtualMachine#certificate_url}
	CertificateUrl *string `field:"optional" json:"certificateUrl" yaml:"certificateUrl"`
}

