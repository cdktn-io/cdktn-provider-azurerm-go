// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqlelasticpool


type MssqlElasticpoolSku struct {
	// The scale up/out capacity, representing server's compute units.
	//
	// For more information see the documentation for your Elasticpool configuration: [vCore-based](https://learn.microsoft.com/azure/sql-database/sql-database-vcore-resource-limits-elastic-pools) or [DTU-based](https://learn.microsoft.com/azure/sql-database/sql-database-dtu-resource-limits-elastic-pools).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#capacity MssqlElasticpool#capacity}
	Capacity *float64 `field:"required" json:"capacity" yaml:"capacity"`
	// The SKU Name for this Elasticpool.
	//
	// The name of the SKU, will be either `vCore` based or `DTU` based. Possible `DTU` based values are `BasicPool`, `StandardPool`, `PremiumPool` while possible `vCore` based values are `GP_Gen4`, `GP_Gen5`, `GP_Fsv2`, `GP_DC`, `BC_Gen4`, `BC_Gen5`, `BC_DC`, `HS_PRMS`, `HS_MOPRMS`, or `HS_Gen5`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#name MssqlElasticpool#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The tier of the particular SKU. For more information see the documentation for your Elasticpool configuration: [vCore-based](https://learn.microsoft.com/azure/sql-database/sql-database-vcore-resource-limits-elastic-pools) or [DTU-based](https://learn.microsoft.com/azure/sql-database/sql-database-dtu-resource-limits-elastic-pools).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#tier MssqlElasticpool#tier}
	Tier *string `field:"required" json:"tier" yaml:"tier"`
	// The `family` of hardware `Gen4`, `Gen5`, `Fsv2`, `MOPRMS`, `PRMS`, or `DC`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#family MssqlElasticpool#family}
	Family *string `field:"optional" json:"family" yaml:"family"`
}

