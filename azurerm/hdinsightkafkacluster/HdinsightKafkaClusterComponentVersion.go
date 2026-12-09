// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package hdinsightkafkacluster


type HdinsightKafkaClusterComponentVersion struct {
	// The version of Kafka which should be used for this HDInsight Kafka Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/hdinsight_kafka_cluster#kafka HdinsightKafkaCluster#kafka}
	Kafka *string `field:"required" json:"kafka" yaml:"kafka"`
}

