// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqlmanagedinstance


type MssqlManagedInstanceAzureActiveDirectoryAdministrator struct {
	// The login username of the Azure AD Administrator of this SQL Managed Instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#login_username MssqlManagedInstance#login_username}
	LoginUsername *string `field:"required" json:"loginUsername" yaml:"loginUsername"`
	// The object ID of the Azure AD Administrator of this SQL Managed Instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#object_id MssqlManagedInstance#object_id}
	ObjectId *string `field:"required" json:"objectId" yaml:"objectId"`
	// The principal type of the Azure AD Administrator of this SQL Managed Instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#principal_type MssqlManagedInstance#principal_type}
	PrincipalType *string `field:"required" json:"principalType" yaml:"principalType"`
	// Whether only Azure AD authentication can be used to log in to this SQL Managed Instance.
	//
	// When `true`, the `administrator_login` and `administrator_login_password` properties can be omitted.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#azuread_authentication_only_enabled MssqlManagedInstance#azuread_authentication_only_enabled}
	AzureadAuthenticationOnlyEnabled interface{} `field:"optional" json:"azureadAuthenticationOnlyEnabled" yaml:"azureadAuthenticationOnlyEnabled"`
	// The tenant ID of the Azure AD Administrator of this SQL Managed Instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#tenant_id MssqlManagedInstance#tenant_id}
	TenantId *string `field:"optional" json:"tenantId" yaml:"tenantId"`
}

