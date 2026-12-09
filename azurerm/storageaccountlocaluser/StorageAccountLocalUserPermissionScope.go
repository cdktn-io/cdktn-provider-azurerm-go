// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storageaccountlocaluser


type StorageAccountLocalUserPermissionScope struct {
	// permissions block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_local_user#permissions StorageAccountLocalUser#permissions}
	Permissions *StorageAccountLocalUserPermissionScopePermissions `field:"required" json:"permissions" yaml:"permissions"`
	// The container name (when `service` is set to `blob`) or the file share name (when `service` is set to `file`), used by the Storage Account Local User.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_local_user#resource_name StorageAccountLocalUser#resource_name}
	ResourceName *string `field:"required" json:"resourceName" yaml:"resourceName"`
	// The storage service used by this Storage Account Local User.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_local_user#service StorageAccountLocalUser#service}
	Service *string `field:"required" json:"service" yaml:"service"`
}

