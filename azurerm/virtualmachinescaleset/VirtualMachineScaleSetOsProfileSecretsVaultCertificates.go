// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualmachinescaleset


type VirtualMachineScaleSetOsProfileSecretsVaultCertificates struct {
	// It is the Base64 encoding of a JSON Object which is encoded in UTF-8 of which the contents need to be `data`, `dataType` and `password`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#certificate_url VirtualMachineScaleSet#certificate_url}
	CertificateUrl *string `field:"required" json:"certificateUrl" yaml:"certificateUrl"`
	// (Required, on windows machines) Specifies the certificate store on the Virtual Machine where the certificate should be added to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#certificate_store VirtualMachineScaleSet#certificate_store}
	CertificateStore *string `field:"optional" json:"certificateStore" yaml:"certificateStore"`
}

