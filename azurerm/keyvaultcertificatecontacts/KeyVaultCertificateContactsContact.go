// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package keyvaultcertificatecontacts


type KeyVaultCertificateContactsContact struct {
	// E-mail address of the contact.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate_contacts#email KeyVaultCertificateContacts#email}
	Email *string `field:"required" json:"email" yaml:"email"`
	// Name of the contact.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate_contacts#name KeyVaultCertificateContacts#name}
	Name *string `field:"optional" json:"name" yaml:"name"`
	// Phone number of the contact.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/key_vault_certificate_contacts#phone KeyVaultCertificateContacts#phone}
	Phone *string `field:"optional" json:"phone" yaml:"phone"`
}

