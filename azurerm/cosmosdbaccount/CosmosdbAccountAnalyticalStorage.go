// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdbaccount


type CosmosdbAccountAnalyticalStorage struct {
	// The schema type of the Analytical Storage for this Cosmos DB account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_account#schema_type CosmosdbAccount#schema_type}
	SchemaType *string `field:"required" json:"schemaType" yaml:"schemaType"`
}

