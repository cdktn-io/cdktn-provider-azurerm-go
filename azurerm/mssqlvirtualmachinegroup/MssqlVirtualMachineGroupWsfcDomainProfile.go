// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqlvirtualmachinegroup


type MssqlVirtualMachineGroupWsfcDomainProfile struct {
	// The subnet type of the SQL Virtual Machine cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine_group#cluster_subnet_type MssqlVirtualMachineGroup#cluster_subnet_type}
	ClusterSubnetType *string `field:"required" json:"clusterSubnetType" yaml:"clusterSubnetType"`
	// The fully qualified name of the domain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine_group#fqdn MssqlVirtualMachineGroup#fqdn}
	Fqdn *string `field:"required" json:"fqdn" yaml:"fqdn"`
	// The account name used for creating cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine_group#cluster_bootstrap_account_name MssqlVirtualMachineGroup#cluster_bootstrap_account_name}
	ClusterBootstrapAccountName *string `field:"optional" json:"clusterBootstrapAccountName" yaml:"clusterBootstrapAccountName"`
	// The account name used for operating cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine_group#cluster_operator_account_name MssqlVirtualMachineGroup#cluster_operator_account_name}
	ClusterOperatorAccountName *string `field:"optional" json:"clusterOperatorAccountName" yaml:"clusterOperatorAccountName"`
	// The organizational Unit path in which the nodes and cluster will be present.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine_group#organizational_unit_path MssqlVirtualMachineGroup#organizational_unit_path}
	OrganizationalUnitPath *string `field:"optional" json:"organizationalUnitPath" yaml:"organizationalUnitPath"`
	// The account name under which SQL service will run on all participating SQL Virtual Machines in the cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine_group#sql_service_account_name MssqlVirtualMachineGroup#sql_service_account_name}
	SqlServiceAccountName *string `field:"optional" json:"sqlServiceAccountName" yaml:"sqlServiceAccountName"`
	// The primary key of the Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine_group#storage_account_primary_key MssqlVirtualMachineGroup#storage_account_primary_key}
	StorageAccountPrimaryKey *string `field:"optional" json:"storageAccountPrimaryKey" yaml:"storageAccountPrimaryKey"`
	// The SAS URL to the Storage Container of the witness Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_virtual_machine_group#storage_account_url MssqlVirtualMachineGroup#storage_account_url}
	StorageAccountUrl *string `field:"optional" json:"storageAccountUrl" yaml:"storageAccountUrl"`
}

