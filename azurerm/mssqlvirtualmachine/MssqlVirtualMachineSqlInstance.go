// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqlvirtualmachine


type MssqlVirtualMachineSqlInstance struct {
	// Whether the SQL Server is optimized for adhoc workloads.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine#adhoc_workloads_optimization_enabled MssqlVirtualMachine#adhoc_workloads_optimization_enabled}
	AdhocWorkloadsOptimizationEnabled interface{} `field:"optional" json:"adhocWorkloadsOptimizationEnabled" yaml:"adhocWorkloadsOptimizationEnabled"`
	// Collation of the SQL Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine#collation MssqlVirtualMachine#collation}
	Collation *string `field:"optional" json:"collation" yaml:"collation"`
	// Whether Instant File Initialization is enabled for the SQL Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine#instant_file_initialization_enabled MssqlVirtualMachine#instant_file_initialization_enabled}
	InstantFileInitializationEnabled interface{} `field:"optional" json:"instantFileInitializationEnabled" yaml:"instantFileInitializationEnabled"`
	// Whether Lock Pages in Memory is enabled for the SQL Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine#lock_pages_in_memory_enabled MssqlVirtualMachine#lock_pages_in_memory_enabled}
	LockPagesInMemoryEnabled interface{} `field:"optional" json:"lockPagesInMemoryEnabled" yaml:"lockPagesInMemoryEnabled"`
	// Maximum Degree of Parallelism of the SQL Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine#max_dop MssqlVirtualMachine#max_dop}
	MaxDop *float64 `field:"optional" json:"maxDop" yaml:"maxDop"`
	// Maximum amount memory that SQL Server Memory Manager can allocate to the SQL Server process.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine#max_server_memory_mb MssqlVirtualMachine#max_server_memory_mb}
	MaxServerMemoryMb *float64 `field:"optional" json:"maxServerMemoryMb" yaml:"maxServerMemoryMb"`
	// Minimum amount memory that SQL Server Memory Manager can allocate to the SQL Server process.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine#min_server_memory_mb MssqlVirtualMachine#min_server_memory_mb}
	MinServerMemoryMb *float64 `field:"optional" json:"minServerMemoryMb" yaml:"minServerMemoryMb"`
}

