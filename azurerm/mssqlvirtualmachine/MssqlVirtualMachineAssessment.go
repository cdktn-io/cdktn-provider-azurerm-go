// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqlvirtualmachine


type MssqlVirtualMachineAssessment struct {
	// Whether Assessment should be enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine#enabled MssqlVirtualMachine#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Whether Assessment should be run immediately.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine#run_immediately MssqlVirtualMachine#run_immediately}
	RunImmediately interface{} `field:"optional" json:"runImmediately" yaml:"runImmediately"`
	// schedule block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine#schedule MssqlVirtualMachine#schedule}
	Schedule *MssqlVirtualMachineAssessmentSchedule `field:"optional" json:"schedule" yaml:"schedule"`
}

