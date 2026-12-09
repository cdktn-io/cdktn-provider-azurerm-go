// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mysqlflexibleserver


type MysqlFlexibleServerCustomerManagedKey struct {
	// The ID of the geo backup Key Vault Key.
	//
	// It can't cross region and need Customer Managed Key in same region as geo backup.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mysql_flexible_server#geo_backup_key_vault_key_id MysqlFlexibleServer#geo_backup_key_vault_key_id}
	GeoBackupKeyVaultKeyId *string `field:"optional" json:"geoBackupKeyVaultKeyId" yaml:"geoBackupKeyVaultKeyId"`
	// The geo backup user Managed Identity ID for a Customer Managed Key.
	//
	// It can't cross region and need identity in same region as geo backup.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mysql_flexible_server#geo_backup_user_assigned_identity_id MysqlFlexibleServer#geo_backup_user_assigned_identity_id}
	GeoBackupUserAssignedIdentityId *string `field:"optional" json:"geoBackupUserAssignedIdentityId" yaml:"geoBackupUserAssignedIdentityId"`
	// The ID of the Key Vault Key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mysql_flexible_server#key_vault_key_id MysqlFlexibleServer#key_vault_key_id}
	KeyVaultKeyId *string `field:"optional" json:"keyVaultKeyId" yaml:"keyVaultKeyId"`
	// The primary user Managed Identity ID for a Customer Managed Key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mysql_flexible_server#primary_user_assigned_identity_id MysqlFlexibleServer#primary_user_assigned_identity_id}
	PrimaryUserAssignedIdentityId *string `field:"optional" json:"primaryUserAssignedIdentityId" yaml:"primaryUserAssignedIdentityId"`
}

