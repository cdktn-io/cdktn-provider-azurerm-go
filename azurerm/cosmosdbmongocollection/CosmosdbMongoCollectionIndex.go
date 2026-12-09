// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdbmongocollection


type CosmosdbMongoCollectionIndex struct {
	// The list of user settable keys for each Cosmos DB Mongo Collection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_mongo_collection#keys CosmosdbMongoCollection#keys}
	Keys *[]*string `field:"required" json:"keys" yaml:"keys"`
	// Whether the index is unique.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_mongo_collection#unique CosmosdbMongoCollection#unique}
	Unique interface{} `field:"optional" json:"unique" yaml:"unique"`
}

