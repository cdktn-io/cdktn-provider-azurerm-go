// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqlserver


type MssqlServerAzureadAdministrator struct {
	// The login username of the Azure AD Administrator of this SQL Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_server#login_username MssqlServer#login_username}
	LoginUsername *string `field:"required" json:"loginUsername" yaml:"loginUsername"`
	// The object ID of the Azure AD Administrator of this SQL Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_server#object_id MssqlServer#object_id}
	ObjectId *string `field:"required" json:"objectId" yaml:"objectId"`
	// Whether only AD Users and administrators (e.g. `azuread_administrator[0].login_username`) can be used to login, or also local database users (e.g. `administrator_login`). When `true`, the `administrator_login` and `administrator_login_password` properties can be omitted.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_server#azuread_authentication_only MssqlServer#azuread_authentication_only}
	AzureadAuthenticationOnly interface{} `field:"optional" json:"azureadAuthenticationOnly" yaml:"azureadAuthenticationOnly"`
	// The tenant ID of the Azure AD Administrator of this SQL Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_server#tenant_id MssqlServer#tenant_id}
	TenantId *string `field:"optional" json:"tenantId" yaml:"tenantId"`
}

