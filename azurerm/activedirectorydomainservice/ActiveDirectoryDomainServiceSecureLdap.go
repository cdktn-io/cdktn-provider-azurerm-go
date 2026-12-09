// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package activedirectorydomainservice


type ActiveDirectoryDomainServiceSecureLdap struct {
	// Whether to enable secure LDAP for the managed domain.
	//
	// For more information, see [official documentation on enabling LDAPS](https://learn.microsoft.com/azure/active-directory-domain-services/tutorial-configure-ldaps), paying particular attention to the section on network security to avoid unnecessarily exposing your service to Internet-borne bruteforce attacks.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service#enabled ActiveDirectoryDomainService#enabled}
	Enabled interface{} `field:"required" json:"enabled" yaml:"enabled"`
	// The certificate/private key to use for LDAPS, as a base64-encoded TripleDES-SHA1 encrypted PKCS#12 bundle (PFX file).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service#pfx_certificate ActiveDirectoryDomainService#pfx_certificate}
	PfxCertificate *string `field:"required" json:"pfxCertificate" yaml:"pfxCertificate"`
	// The password to use for decrypting the PKCS#12 bundle (PFX file).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service#pfx_certificate_password ActiveDirectoryDomainService#pfx_certificate_password}
	PfxCertificatePassword *string `field:"required" json:"pfxCertificatePassword" yaml:"pfxCertificatePassword"`
	// Whether to enable external access to LDAPS over the Internet.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service#external_access_enabled ActiveDirectoryDomainService#external_access_enabled}
	ExternalAccessEnabled interface{} `field:"optional" json:"externalAccessEnabled" yaml:"externalAccessEnabled"`
}

