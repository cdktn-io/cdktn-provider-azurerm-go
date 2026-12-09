// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package hdinsighthadoopcluster


type HdinsightHadoopClusterRolesEdgeNodeInstallScriptAction struct {
	// The name of the install script action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_hadoop_cluster#name HdinsightHadoopCluster#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The URI pointing to the script to run during the installation of the edge node.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_hadoop_cluster#uri HdinsightHadoopCluster#uri}
	Uri *string `field:"required" json:"uri" yaml:"uri"`
	// The parameters for the script.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_hadoop_cluster#parameters HdinsightHadoopCluster#parameters}
	Parameters *string `field:"optional" json:"parameters" yaml:"parameters"`
}

