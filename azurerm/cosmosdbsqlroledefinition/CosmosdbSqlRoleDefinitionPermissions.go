// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdbsqlroledefinition


type CosmosdbSqlRoleDefinitionPermissions struct {
	// A list of data actions that are allowed for the Cosmos DB SQL Role Definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_sql_role_definition#data_actions CosmosdbSqlRoleDefinition#data_actions}
	DataActions *[]*string `field:"required" json:"dataActions" yaml:"dataActions"`
}

