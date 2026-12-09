// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package hdinsightsparkcluster


type HdinsightSparkClusterStorageAccount struct {
	// Whether this is the Default Storage Account for the HDInsight Hadoop Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_spark_cluster#is_default HdinsightSparkCluster#is_default}
	IsDefault interface{} `field:"required" json:"isDefault" yaml:"isDefault"`
	// The Access Key which should be used to connect to the Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_spark_cluster#storage_account_key HdinsightSparkCluster#storage_account_key}
	StorageAccountKey *string `field:"required" json:"storageAccountKey" yaml:"storageAccountKey"`
	// The URL of the Storage Container.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_spark_cluster#storage_container_url HdinsightSparkCluster#storage_container_url}
	StorageContainerUrl *string `field:"required" json:"storageContainerUrl" yaml:"storageContainerUrl"`
	// The ID of the Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_spark_cluster#storage_account_id HdinsightSparkCluster#storage_account_id}
	StorageAccountId *string `field:"optional" json:"storageAccountId" yaml:"storageAccountId"`
}

