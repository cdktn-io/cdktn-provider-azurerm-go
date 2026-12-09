// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdbcassandracluster


type CosmosdbCassandraClusterIdentity struct {
	// The type of Managed Service Identity to configure on this resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_cassandra_cluster#type CosmosdbCassandraCluster#type}
	Type *string `field:"required" json:"type" yaml:"type"`
}

