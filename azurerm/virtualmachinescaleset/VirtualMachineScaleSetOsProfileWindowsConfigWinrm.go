// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualmachinescaleset


type VirtualMachineScaleSetOsProfileWindowsConfigWinrm struct {
	// The protocol of the listener.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#protocol VirtualMachineScaleSet#protocol}
	Protocol *string `field:"required" json:"protocol" yaml:"protocol"`
	// The URL of the certificate with which new Virtual Machines are provisioned.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#certificate_url VirtualMachineScaleSet#certificate_url}
	CertificateUrl *string `field:"optional" json:"certificateUrl" yaml:"certificateUrl"`
}

