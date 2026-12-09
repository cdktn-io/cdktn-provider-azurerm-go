// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdbaccount


type CosmosdbAccountRestoreDatabase struct {
	// The database name for the restore request.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_account#name CosmosdbAccount#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// A list of the collection names for the restore request.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_account#collection_names CosmosdbAccount#collection_names}
	CollectionNames *[]*string `field:"optional" json:"collectionNames" yaml:"collectionNames"`
}

