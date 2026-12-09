// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdbaccount


type CosmosdbAccountRestore struct {
	// The creation time of the database or the collection (Datetime Format `RFC 3339`).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_account#restore_timestamp_in_utc CosmosdbAccount#restore_timestamp_in_utc}
	RestoreTimestampInUtc *string `field:"required" json:"restoreTimestampInUtc" yaml:"restoreTimestampInUtc"`
	// The resource ID of the restorable database account from which the restore has to be initiated.
	//
	// The example is `/subscriptions/{subscriptionId}/providers/Microsoft.DocumentDB/locations/{location}/restorableDatabaseAccounts/{restorableDatabaseAccountName}`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_account#source_cosmosdb_account_id CosmosdbAccount#source_cosmosdb_account_id}
	SourceCosmosdbAccountId *string `field:"required" json:"sourceCosmosdbAccountId" yaml:"sourceCosmosdbAccountId"`
	// database block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_account#database CosmosdbAccount#database}
	Database interface{} `field:"optional" json:"database" yaml:"database"`
	// gremlin_database block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_account#gremlin_database CosmosdbAccount#gremlin_database}
	GremlinDatabase interface{} `field:"optional" json:"gremlinDatabase" yaml:"gremlinDatabase"`
	// A list of specific tables available for restore.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_account#tables_to_restore CosmosdbAccount#tables_to_restore}
	TablesToRestore *[]*string `field:"optional" json:"tablesToRestore" yaml:"tablesToRestore"`
}

