// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kustocluster


type KustoClusterSku struct {
	// The name of the SKU.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#name KustoCluster#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The node count for the cluster. Boundaries depend on the SKU name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#capacity KustoCluster#capacity}
	Capacity *float64 `field:"optional" json:"capacity" yaml:"capacity"`
}

