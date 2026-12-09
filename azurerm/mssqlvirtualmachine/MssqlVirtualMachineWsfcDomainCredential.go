// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqlvirtualmachine


type MssqlVirtualMachineWsfcDomainCredential struct {
	// The account password used for creating cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine#cluster_bootstrap_account_password MssqlVirtualMachine#cluster_bootstrap_account_password}
	ClusterBootstrapAccountPassword *string `field:"required" json:"clusterBootstrapAccountPassword" yaml:"clusterBootstrapAccountPassword"`
	// The account password used for operating cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine#cluster_operator_account_password MssqlVirtualMachine#cluster_operator_account_password}
	ClusterOperatorAccountPassword *string `field:"required" json:"clusterOperatorAccountPassword" yaml:"clusterOperatorAccountPassword"`
	// The account password under which SQL service will run on all participating SQL Virtual Machines in the cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine#sql_service_account_password MssqlVirtualMachine#sql_service_account_password}
	SqlServiceAccountPassword *string `field:"required" json:"sqlServiceAccountPassword" yaml:"sqlServiceAccountPassword"`
}

