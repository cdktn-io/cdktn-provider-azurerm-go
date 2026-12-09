// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqlvirtualmachine


type MssqlVirtualMachineStorageConfigurationDataSettings struct {
	// The SQL Server default path.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine#default_file_path MssqlVirtualMachine#default_file_path}
	DefaultFilePath *string `field:"required" json:"defaultFilePath" yaml:"defaultFilePath"`
	// A list of Logical Unit Numbers for the disks.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine#luns MssqlVirtualMachine#luns}
	Luns *[]*float64 `field:"required" json:"luns" yaml:"luns"`
}

