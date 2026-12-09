// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package hdinsightsparkcluster


type HdinsightSparkClusterRolesZookeeperNodeScriptActions struct {
	// The name of the script action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_spark_cluster#name HdinsightSparkCluster#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The URI to the script.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_spark_cluster#uri HdinsightSparkCluster#uri}
	Uri *string `field:"required" json:"uri" yaml:"uri"`
	// The parameters for the script provided.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_spark_cluster#parameters HdinsightSparkCluster#parameters}
	Parameters *string `field:"optional" json:"parameters" yaml:"parameters"`
}

