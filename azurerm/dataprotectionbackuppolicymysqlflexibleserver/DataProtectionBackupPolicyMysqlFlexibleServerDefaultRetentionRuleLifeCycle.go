// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dataprotectionbackuppolicymysqlflexibleserver


type DataProtectionBackupPolicyMysqlFlexibleServerDefaultRetentionRuleLifeCycle struct {
	// The type of data store.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_policy_mysql_flexible_server#data_store_type DataProtectionBackupPolicyMysqlFlexibleServer#data_store_type}
	DataStoreType *string `field:"required" json:"dataStoreType" yaml:"dataStoreType"`
	// The retention duration up to which the backups are to be retained in the data stores.
	//
	// It should follow `ISO 8601` duration format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_policy_mysql_flexible_server#duration DataProtectionBackupPolicyMysqlFlexibleServer#duration}
	Duration *string `field:"required" json:"duration" yaml:"duration"`
}

