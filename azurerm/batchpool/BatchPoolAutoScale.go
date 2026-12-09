// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package batchpool


type BatchPoolAutoScale struct {
	// The autoscale formula that needs to be used for scaling the Batch pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#formula BatchPool#formula}
	Formula *string `field:"required" json:"formula" yaml:"formula"`
	// The interval to wait before evaluating if the pool needs to be scaled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#evaluation_interval BatchPool#evaluation_interval}
	EvaluationInterval *string `field:"optional" json:"evaluationInterval" yaml:"evaluationInterval"`
}

