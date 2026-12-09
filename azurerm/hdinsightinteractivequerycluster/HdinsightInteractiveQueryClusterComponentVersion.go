// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package hdinsightinteractivequerycluster


type HdinsightInteractiveQueryClusterComponentVersion struct {
	// The version of Interactive Query which should be used for this HDInsight Interactive Query Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_interactive_query_cluster#interactive_hive HdinsightInteractiveQueryCluster#interactive_hive}
	InteractiveHive *string `field:"required" json:"interactiveHive" yaml:"interactiveHive"`
}

