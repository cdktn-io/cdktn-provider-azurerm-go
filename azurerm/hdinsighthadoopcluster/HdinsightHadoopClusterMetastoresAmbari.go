// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package hdinsighthadoopcluster


type HdinsightHadoopClusterMetastoresAmbari struct {
	// The external metastore's existing SQL database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_hadoop_cluster#database_name HdinsightHadoopCluster#database_name}
	DatabaseName *string `field:"required" json:"databaseName" yaml:"databaseName"`
	// The external metastore's existing SQL server admin password.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_hadoop_cluster#password HdinsightHadoopCluster#password}
	Password *string `field:"required" json:"password" yaml:"password"`
	// The fully-qualified domain name (FQDN) of the SQL server to use for the metastore.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_hadoop_cluster#server HdinsightHadoopCluster#server}
	Server *string `field:"required" json:"server" yaml:"server"`
	// The external metastore's existing SQL server admin username.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_hadoop_cluster#username HdinsightHadoopCluster#username}
	Username *string `field:"required" json:"username" yaml:"username"`
}

