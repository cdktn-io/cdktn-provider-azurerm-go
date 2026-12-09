// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package postgresqlflexibleserver


type PostgresqlFlexibleServerAuthentication struct {
	// Whether Active Directory authentication is allowed to access the PostgreSQL Flexible Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#active_directory_auth_enabled PostgresqlFlexibleServer#active_directory_auth_enabled}
	ActiveDirectoryAuthEnabled interface{} `field:"optional" json:"activeDirectoryAuthEnabled" yaml:"activeDirectoryAuthEnabled"`
	// Whether password authentication is allowed to access the PostgreSQL Flexible Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#password_auth_enabled PostgresqlFlexibleServer#password_auth_enabled}
	PasswordAuthEnabled interface{} `field:"optional" json:"passwordAuthEnabled" yaml:"passwordAuthEnabled"`
	// The Tenant ID of the Azure Active Directory which is used by the Active Directory authentication.
	//
	// `active_directory_auth_enabled` must be set to `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#tenant_id PostgresqlFlexibleServer#tenant_id}
	TenantId *string `field:"optional" json:"tenantId" yaml:"tenantId"`
}

