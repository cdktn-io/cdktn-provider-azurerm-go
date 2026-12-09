// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdbsqlcontainer


type CosmosdbSqlContainerUniqueKey struct {
	// A list of paths to use for this unique key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_sql_container#paths CosmosdbSqlContainer#paths}
	Paths *[]*string `field:"required" json:"paths" yaml:"paths"`
}

