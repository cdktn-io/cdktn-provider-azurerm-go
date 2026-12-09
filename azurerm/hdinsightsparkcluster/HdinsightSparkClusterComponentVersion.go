// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package hdinsightsparkcluster


type HdinsightSparkClusterComponentVersion struct {
	// The version of Spark which should be used for this HDInsight Spark Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_spark_cluster#spark HdinsightSparkCluster#spark}
	Spark *string `field:"required" json:"spark" yaml:"spark"`
}

