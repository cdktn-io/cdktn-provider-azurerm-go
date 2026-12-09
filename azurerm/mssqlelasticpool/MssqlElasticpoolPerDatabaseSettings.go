// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqlelasticpool


type MssqlElasticpoolPerDatabaseSettings struct {
	// The maximum capacity any one database can consume.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#max_capacity MssqlElasticpool#max_capacity}
	MaxCapacity *float64 `field:"required" json:"maxCapacity" yaml:"maxCapacity"`
	// The minimum capacity all databases are guaranteed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#min_capacity MssqlElasticpool#min_capacity}
	MinCapacity *float64 `field:"required" json:"minCapacity" yaml:"minCapacity"`
}

