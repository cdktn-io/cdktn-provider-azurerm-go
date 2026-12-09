// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package activedirectorydomainservice


type ActiveDirectoryDomainServiceSecurity struct {
	// Whether to enable Kerberos Armoring.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service#kerberos_armoring_enabled ActiveDirectoryDomainService#kerberos_armoring_enabled}
	KerberosArmoringEnabled interface{} `field:"optional" json:"kerberosArmoringEnabled" yaml:"kerberosArmoringEnabled"`
	// Whether to enable Kerberos RC4 Encryption.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service#kerberos_rc4_encryption_enabled ActiveDirectoryDomainService#kerberos_rc4_encryption_enabled}
	KerberosRc4EncryptionEnabled interface{} `field:"optional" json:"kerberosRc4EncryptionEnabled" yaml:"kerberosRc4EncryptionEnabled"`
	// Whether to enable legacy NTLM v1 support.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service#ntlm_v1_enabled ActiveDirectoryDomainService#ntlm_v1_enabled}
	NtlmV1Enabled interface{} `field:"optional" json:"ntlmV1Enabled" yaml:"ntlmV1Enabled"`
	// Whether to synchronize Kerberos password hashes to the managed domain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service#sync_kerberos_passwords ActiveDirectoryDomainService#sync_kerberos_passwords}
	SyncKerberosPasswords interface{} `field:"optional" json:"syncKerberosPasswords" yaml:"syncKerberosPasswords"`
	// Whether to synchronize NTLM password hashes to the managed domain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service#sync_ntlm_passwords ActiveDirectoryDomainService#sync_ntlm_passwords}
	SyncNtlmPasswords interface{} `field:"optional" json:"syncNtlmPasswords" yaml:"syncNtlmPasswords"`
	// Whether to synchronize on-premises password hashes to the managed domain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service#sync_on_prem_passwords ActiveDirectoryDomainService#sync_on_prem_passwords}
	SyncOnPremPasswords interface{} `field:"optional" json:"syncOnPremPasswords" yaml:"syncOnPremPasswords"`
	// Whether to enable legacy TLS v1 support.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service#tls_v1_enabled ActiveDirectoryDomainService#tls_v1_enabled}
	TlsV1Enabled interface{} `field:"optional" json:"tlsV1Enabled" yaml:"tlsV1Enabled"`
}

