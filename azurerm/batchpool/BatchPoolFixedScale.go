// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package batchpool


type BatchPoolFixedScale struct {
	// It determines what to do with a node and its running task(s) if the pool size is decreasing.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#node_deallocation_method BatchPool#node_deallocation_method}
	NodeDeallocationMethod *string `field:"optional" json:"nodeDeallocationMethod" yaml:"nodeDeallocationMethod"`
	// The timeout for resize operations.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#resize_timeout BatchPool#resize_timeout}
	ResizeTimeout *string `field:"optional" json:"resizeTimeout" yaml:"resizeTimeout"`
	// The number of nodes in the Batch pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#target_dedicated_nodes BatchPool#target_dedicated_nodes}
	TargetDedicatedNodes *float64 `field:"optional" json:"targetDedicatedNodes" yaml:"targetDedicatedNodes"`
	// The number of low priority nodes in the Batch pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#target_low_priority_nodes BatchPool#target_low_priority_nodes}
	TargetLowPriorityNodes *float64 `field:"optional" json:"targetLowPriorityNodes" yaml:"targetLowPriorityNodes"`
}

