// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqljobstep


type MssqlJobStepOutputTarget struct {
	// The ID of the output database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_job_step#mssql_database_id MssqlJobStep#mssql_database_id}
	MssqlDatabaseId *string `field:"required" json:"mssqlDatabaseId" yaml:"mssqlDatabaseId"`
	// The name of the output table.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_job_step#table_name MssqlJobStep#table_name}
	TableName *string `field:"required" json:"tableName" yaml:"tableName"`
	// The ID of the Elastic Job Credential to use when connecting to the output destination.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_job_step#job_credential_id MssqlJobStep#job_credential_id}
	JobCredentialId *string `field:"optional" json:"jobCredentialId" yaml:"jobCredentialId"`
	// The name of the output schema.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_job_step#schema_name MssqlJobStep#schema_name}
	SchemaName *string `field:"optional" json:"schemaName" yaml:"schemaName"`
}

