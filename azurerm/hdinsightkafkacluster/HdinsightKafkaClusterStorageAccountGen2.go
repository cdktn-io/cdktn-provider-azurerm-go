// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package hdinsightkafkacluster


type HdinsightKafkaClusterStorageAccountGen2 struct {
	// The ID of the Gen2 Filesystem.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_kafka_cluster#filesystem_id HdinsightKafkaCluster#filesystem_id}
	FilesystemId *string `field:"required" json:"filesystemId" yaml:"filesystemId"`
	// Whether this is the Default Storage Account for the HDInsight Hadoop Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_kafka_cluster#is_default HdinsightKafkaCluster#is_default}
	IsDefault interface{} `field:"required" json:"isDefault" yaml:"isDefault"`
	// The ID of the Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_kafka_cluster#storage_account_id HdinsightKafkaCluster#storage_account_id}
	StorageAccountId *string `field:"required" json:"storageAccountId" yaml:"storageAccountId"`
	// The ID of User Assigned Identity to use for accessing the Gen2 filesystem.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_kafka_cluster#user_assigned_identity_id HdinsightKafkaCluster#user_assigned_identity_id}
	UserAssignedIdentityId *string `field:"required" json:"userAssignedIdentityId" yaml:"userAssignedIdentityId"`
}

