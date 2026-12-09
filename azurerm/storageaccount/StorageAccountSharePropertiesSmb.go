// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storageaccount


type StorageAccountSharePropertiesSmb struct {
	// A set of SMB authentication methods.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#authentication_types StorageAccount#authentication_types}
	AuthenticationTypes *[]*string `field:"optional" json:"authenticationTypes" yaml:"authenticationTypes"`
	// A set of SMB channel encryption.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#channel_encryption_type StorageAccount#channel_encryption_type}
	ChannelEncryptionType *[]*string `field:"optional" json:"channelEncryptionType" yaml:"channelEncryptionType"`
	// A set of Kerberos ticket encryption.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#kerberos_ticket_encryption_type StorageAccount#kerberos_ticket_encryption_type}
	KerberosTicketEncryptionType *[]*string `field:"optional" json:"kerberosTicketEncryptionType" yaml:"kerberosTicketEncryptionType"`
	// Whether multichannel is enabled. This is only supported on Premium Storage Accounts.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#multichannel_enabled StorageAccount#multichannel_enabled}
	MultichannelEnabled interface{} `field:"optional" json:"multichannelEnabled" yaml:"multichannelEnabled"`
	// A set of SMB protocol versions.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#versions StorageAccount#versions}
	Versions *[]*string `field:"optional" json:"versions" yaml:"versions"`
}

