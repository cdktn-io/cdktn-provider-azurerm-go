// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdbgremlingraph


type CosmosdbGremlinGraphIndexPolicyCompositeIndexIndex struct {
	// Order of the index.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_gremlin_graph#order CosmosdbGremlinGraph#order}
	Order *string `field:"required" json:"order" yaml:"order"`
	// Path to apply the indexing behaviour to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_gremlin_graph#path CosmosdbGremlinGraph#path}
	Path *string `field:"required" json:"path" yaml:"path"`
}

