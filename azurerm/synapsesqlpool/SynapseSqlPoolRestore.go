// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package synapsesqlpool


type SynapseSqlPoolRestore struct {
	// The Snapshot time to restore formatted as an RFC3339 date string.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_sql_pool#point_in_time SynapseSqlPool#point_in_time}
	PointInTime *string `field:"required" json:"pointInTime" yaml:"pointInTime"`
	// The ID of the Synapse SQL Pool or SQL Database which is to restore.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_sql_pool#source_database_id SynapseSqlPool#source_database_id}
	SourceDatabaseId *string `field:"required" json:"sourceDatabaseId" yaml:"sourceDatabaseId"`
}

