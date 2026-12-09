// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kustoattacheddatabaseconfiguration


type KustoAttachedDatabaseConfigurationSharing struct {
	// List of external tables exclude from the follower database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_attached_database_configuration#external_tables_to_exclude KustoAttachedDatabaseConfiguration#external_tables_to_exclude}
	ExternalTablesToExclude *[]*string `field:"optional" json:"externalTablesToExclude" yaml:"externalTablesToExclude"`
	// List of external tables to include in the follower database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_attached_database_configuration#external_tables_to_include KustoAttachedDatabaseConfiguration#external_tables_to_include}
	ExternalTablesToInclude *[]*string `field:"optional" json:"externalTablesToInclude" yaml:"externalTablesToInclude"`
	// List of functions to exclude from the follower database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_attached_database_configuration#functions_to_exclude KustoAttachedDatabaseConfiguration#functions_to_exclude}
	FunctionsToExclude *[]*string `field:"optional" json:"functionsToExclude" yaml:"functionsToExclude"`
	// List of functions to include in the follower database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_attached_database_configuration#functions_to_include KustoAttachedDatabaseConfiguration#functions_to_include}
	FunctionsToInclude *[]*string `field:"optional" json:"functionsToInclude" yaml:"functionsToInclude"`
	// List of materialized views exclude from the follower database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_attached_database_configuration#materialized_views_to_exclude KustoAttachedDatabaseConfiguration#materialized_views_to_exclude}
	MaterializedViewsToExclude *[]*string `field:"optional" json:"materializedViewsToExclude" yaml:"materializedViewsToExclude"`
	// List of materialized views to include in the follower database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_attached_database_configuration#materialized_views_to_include KustoAttachedDatabaseConfiguration#materialized_views_to_include}
	MaterializedViewsToInclude *[]*string `field:"optional" json:"materializedViewsToInclude" yaml:"materializedViewsToInclude"`
	// List of tables to exclude from the follower database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_attached_database_configuration#tables_to_exclude KustoAttachedDatabaseConfiguration#tables_to_exclude}
	TablesToExclude *[]*string `field:"optional" json:"tablesToExclude" yaml:"tablesToExclude"`
	// List of tables to include in the follower database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_attached_database_configuration#tables_to_include KustoAttachedDatabaseConfiguration#tables_to_include}
	TablesToInclude *[]*string `field:"optional" json:"tablesToInclude" yaml:"tablesToInclude"`
}

