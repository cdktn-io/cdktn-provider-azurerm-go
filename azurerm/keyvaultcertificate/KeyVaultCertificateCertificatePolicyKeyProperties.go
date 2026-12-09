// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package keyvaultcertificate


type KeyVaultCertificateCertificatePolicyKeyProperties struct {
	// Whether this certificate is exportable.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate#exportable KeyVaultCertificate#exportable}
	Exportable interface{} `field:"required" json:"exportable" yaml:"exportable"`
	// The type of key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate#key_type KeyVaultCertificate#key_type}
	KeyType *string `field:"required" json:"keyType" yaml:"keyType"`
	// Whether the key is reusable.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate#reuse_key KeyVaultCertificate#reuse_key}
	ReuseKey interface{} `field:"required" json:"reuseKey" yaml:"reuseKey"`
	// The curve to use when creating an `EC` key.
	//
	// This field will be required in a future release if `key_type` is `EC` or `EC-HSM`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate#curve KeyVaultCertificate#curve}
	Curve *string `field:"optional" json:"curve" yaml:"curve"`
	// The size of the key used in the certificate. This property is required when using RSA keys.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate#key_size KeyVaultCertificate#key_size}
	KeySize *float64 `field:"optional" json:"keySize" yaml:"keySize"`
}

