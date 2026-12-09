// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqldatabase


type MssqlDatabaseShortTermRetentionPolicy struct {
	// Point In Time Restore configuration. Value has to be between `1` and `35`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#retention_days MssqlDatabase#retention_days}
	RetentionDays *float64 `field:"required" json:"retentionDays" yaml:"retentionDays"`
	// The hours between each differential backup.
	//
	// This is only applicable to live databases but not dropped databases. Value has to be `12` or `24`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#backup_interval_in_hours MssqlDatabase#backup_interval_in_hours}
	BackupIntervalInHours *float64 `field:"optional" json:"backupIntervalInHours" yaml:"backupIntervalInHours"`
}

