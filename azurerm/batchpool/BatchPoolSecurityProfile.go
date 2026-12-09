// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package batchpool


type BatchPoolSecurityProfile struct {
	// Whether to enable host encryption for the Virtual Machine or Virtual Machine Scale Set.
	//
	// This will enable the encryption for all the disks including Resource/Temp disk at host itself.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#host_encryption_enabled BatchPool#host_encryption_enabled}
	HostEncryptionEnabled interface{} `field:"optional" json:"hostEncryptionEnabled" yaml:"hostEncryptionEnabled"`
	// Whether to enable secure boot for the Virtual Machine or Virtual Machine Scale Set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#secure_boot_enabled BatchPool#secure_boot_enabled}
	SecureBootEnabled interface{} `field:"optional" json:"secureBootEnabled" yaml:"secureBootEnabled"`
	// The security type of the Virtual Machine.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#security_type BatchPool#security_type}
	SecurityType *string `field:"optional" json:"securityType" yaml:"securityType"`
	// Whether to enable virtual trusted platform module (vTPM) for the Virtual Machine or Virtual Machine Scale Set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#vtpm_enabled BatchPool#vtpm_enabled}
	VtpmEnabled interface{} `field:"optional" json:"vtpmEnabled" yaml:"vtpmEnabled"`
}

