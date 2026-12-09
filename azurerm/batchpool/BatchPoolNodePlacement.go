// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package batchpool


type BatchPoolNodePlacement struct {
	// The placement policy for allocating nodes in the pool.
	//
	// `Regional`: All nodes in the pool will be allocated in the same region; `Zonal`: Nodes in the pool will be spread across different zones with the best effort balancing.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#policy BatchPool#policy}
	Policy *string `field:"optional" json:"policy" yaml:"policy"`
}

