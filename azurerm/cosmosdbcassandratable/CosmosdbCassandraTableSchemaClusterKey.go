// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdbcassandratable


type CosmosdbCassandraTableSchemaClusterKey struct {
	// Name of the cluster key to be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_cassandra_table#name CosmosdbCassandraTable#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Order of the key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_cassandra_table#order_by CosmosdbCassandraTable#order_by}
	OrderBy *string `field:"required" json:"orderBy" yaml:"orderBy"`
}

