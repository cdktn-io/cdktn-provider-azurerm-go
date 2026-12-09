// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storageaccount


type StorageAccountAzureFilesAuthenticationActiveDirectory struct {
	// The domain GUID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#domain_guid StorageAccount#domain_guid}
	DomainGuid *string `field:"required" json:"domainGuid" yaml:"domainGuid"`
	// The primary domain that the AD DNS server is authoritative for.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#domain_name StorageAccount#domain_name}
	DomainName *string `field:"required" json:"domainName" yaml:"domainName"`
	// The security identifier (SID).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#domain_sid StorageAccount#domain_sid}
	DomainSid *string `field:"optional" json:"domainSid" yaml:"domainSid"`
	// The Active Directory forest.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#forest_name StorageAccount#forest_name}
	ForestName *string `field:"optional" json:"forestName" yaml:"forestName"`
	// The NetBIOS domain name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#netbios_domain_name StorageAccount#netbios_domain_name}
	NetbiosDomainName *string `field:"optional" json:"netbiosDomainName" yaml:"netbiosDomainName"`
	// The security identifier (SID) for Azure Storage.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#storage_sid StorageAccount#storage_sid}
	StorageSid *string `field:"optional" json:"storageSid" yaml:"storageSid"`
}

