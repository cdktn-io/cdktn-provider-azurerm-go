// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mongocluster


type MongoClusterRestore struct {
	// The point in time (in UTC) to restore from, in ISO 8601 format (e.g., `2024-01-01T00:00:00Z`).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#point_in_time_utc MongoCluster#point_in_time_utc}
	PointInTimeUtc *string `field:"required" json:"pointInTimeUtc" yaml:"pointInTimeUtc"`
	// The ID of the source MongoDB Cluster to restore from.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#source_id MongoCluster#source_id}
	SourceId *string `field:"required" json:"sourceId" yaml:"sourceId"`
}

