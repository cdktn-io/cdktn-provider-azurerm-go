// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package oracleexascaledatabasestoragevault


type OracleExascaleDatabaseStorageVaultHighCapacityDatabaseStorage struct {
	// Total capacity in gigabytes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/oracle_exascale_database_storage_vault#total_size_in_gb OracleExascaleDatabaseStorageVault#total_size_in_gb}
	TotalSizeInGb *float64 `field:"required" json:"totalSizeInGb" yaml:"totalSizeInGb"`
}

