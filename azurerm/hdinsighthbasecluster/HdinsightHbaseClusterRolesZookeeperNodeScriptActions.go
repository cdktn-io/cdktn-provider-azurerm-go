// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package hdinsighthbasecluster


type HdinsightHbaseClusterRolesZookeeperNodeScriptActions struct {
	// The name of the script action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_hbase_cluster#name HdinsightHbaseCluster#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The URI to the script.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_hbase_cluster#uri HdinsightHbaseCluster#uri}
	Uri *string `field:"required" json:"uri" yaml:"uri"`
	// The parameters for the script provided.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_hbase_cluster#parameters HdinsightHbaseCluster#parameters}
	Parameters *string `field:"optional" json:"parameters" yaml:"parameters"`
}

