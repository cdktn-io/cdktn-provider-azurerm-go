// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualmachine


type VirtualMachineOsProfileSecretsVaultCertificates struct {
	// The ID of the Key Vault Secret.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#certificate_url VirtualMachine#certificate_url}
	CertificateUrl *string `field:"required" json:"certificateUrl" yaml:"certificateUrl"`
	// The certificate store on the Virtual Machine where the certificate should be added to, such as `My`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine#certificate_store VirtualMachine#certificate_store}
	CertificateStore *string `field:"optional" json:"certificateStore" yaml:"certificateStore"`
}

