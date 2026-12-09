// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqlmanageddatabase


type MssqlManagedDatabasePointInTimeRestore struct {
	// The point in time for the restore from `source_database_id`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_database#restore_point_in_time MssqlManagedDatabase#restore_point_in_time}
	RestorePointInTime *string `field:"required" json:"restorePointInTime" yaml:"restorePointInTime"`
	// The source database ID that will be used to restore from.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_database#source_database_id MssqlManagedDatabase#source_database_id}
	SourceDatabaseId *string `field:"required" json:"sourceDatabaseId" yaml:"sourceDatabaseId"`
}

