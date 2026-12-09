// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storageaccountlocaluser


type StorageAccountLocalUserPermissionScopePermissions struct {
	// Whether the Local User has the create permission for this scope.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_local_user#create StorageAccountLocalUser#create}
	Create interface{} `field:"optional" json:"create" yaml:"create"`
	// Whether the Local User has the delete permission for this scope.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_local_user#delete StorageAccountLocalUser#delete}
	Delete interface{} `field:"optional" json:"delete" yaml:"delete"`
	// Whether the Local User has the list permission for this scope.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_local_user#list StorageAccountLocalUser#list}
	List interface{} `field:"optional" json:"list" yaml:"list"`
	// Whether the Local User has the read permission for this scope.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_local_user#read StorageAccountLocalUser#read}
	Read interface{} `field:"optional" json:"read" yaml:"read"`
	// Whether the Local User has the write permission for this scope.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_local_user#write StorageAccountLocalUser#write}
	Write interface{} `field:"optional" json:"write" yaml:"write"`
}

