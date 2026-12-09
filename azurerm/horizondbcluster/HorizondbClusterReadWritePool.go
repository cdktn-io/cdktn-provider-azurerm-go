// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package horizondbcluster


type HorizondbClusterReadWritePool struct {
	// compute block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/horizondb_cluster#compute HorizondbCluster#compute}
	Compute *HorizondbClusterReadWritePoolCompute `field:"required" json:"compute" yaml:"compute"`
	// The high-availability mode.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/horizondb_cluster#high_availability_mode HorizondbCluster#high_availability_mode}
	HighAvailabilityMode *string `field:"required" json:"highAvailabilityMode" yaml:"highAvailabilityMode"`
	// The name of the Pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/horizondb_cluster#name HorizondbCluster#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The number of nodes allocated to the Pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/horizondb_cluster#node_count HorizondbCluster#node_count}
	NodeCount *float64 `field:"required" json:"nodeCount" yaml:"nodeCount"`
}

