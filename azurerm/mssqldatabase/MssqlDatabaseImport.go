// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqldatabase


type MssqlDatabaseImport struct {
	// The name of the SQL administrator.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#administrator_login MssqlDatabase#administrator_login}
	AdministratorLogin *string `field:"required" json:"administratorLogin" yaml:"administratorLogin"`
	// The password of the SQL administrator.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#administrator_login_password MssqlDatabase#administrator_login_password}
	AdministratorLoginPassword *string `field:"required" json:"administratorLoginPassword" yaml:"administratorLoginPassword"`
	// The type of authentication used to access the server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#authentication_type MssqlDatabase#authentication_type}
	AuthenticationType *string `field:"required" json:"authenticationType" yaml:"authenticationType"`
	// The access key for the Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#storage_key MssqlDatabase#storage_key}
	StorageKey *string `field:"required" json:"storageKey" yaml:"storageKey"`
	// The type of access key for the Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#storage_key_type MssqlDatabase#storage_key_type}
	StorageKeyType *string `field:"required" json:"storageKeyType" yaml:"storageKeyType"`
	// The blob URI of the .bacpac file.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#storage_uri MssqlDatabase#storage_uri}
	StorageUri *string `field:"required" json:"storageUri" yaml:"storageUri"`
	// The resource ID for the Storage Account used to store BACPAC file.
	//
	// If set, Private Endpoint connection will be created for the Storage Account. Must match Storage Account used for storage_uri parameter.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#storage_account_id MssqlDatabase#storage_account_id}
	StorageAccountId *string `field:"optional" json:"storageAccountId" yaml:"storageAccountId"`
}

