// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdbaccount


type CosmosdbAccountRestoreGremlinDatabase struct {
	// The Gremlin Database name for the restore request.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_account#name CosmosdbAccount#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// A list of the Graph names for the restore request.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_account#graph_names CosmosdbAccount#graph_names}
	GraphNames *[]*string `field:"optional" json:"graphNames" yaml:"graphNames"`
}

