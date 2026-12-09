// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package linuxvirtualmachine


type LinuxVirtualMachineAdminSshKey struct {
	// The Public Key which should be used for authentication, which needs to be in `ssh-rsa` format with at least 2048-bit or in `ssh-ed25519` format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/linux_virtual_machine#public_key LinuxVirtualMachine#public_key}
	PublicKey *string `field:"required" json:"publicKey" yaml:"publicKey"`
	// The Username for which this Public SSH Key should be configured.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/linux_virtual_machine#username LinuxVirtualMachine#username}
	Username *string `field:"required" json:"username" yaml:"username"`
}

