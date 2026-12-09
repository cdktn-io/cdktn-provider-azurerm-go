// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package batchpool


type BatchPoolTaskSchedulingPolicy struct {
	// `Pack` means as many tasks as possible (taskSlotsPerNode) should be assigned to each node in the pool before any tasks are assigned to the next node in the pool.
	//
	// `Spread` means that tasks should be assigned evenly across all nodes in the pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#node_fill_type BatchPool#node_fill_type}
	NodeFillType *string `field:"optional" json:"nodeFillType" yaml:"nodeFillType"`
}

