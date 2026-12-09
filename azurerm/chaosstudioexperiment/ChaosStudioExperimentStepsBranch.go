// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package chaosstudioexperiment


type ChaosStudioExperimentStepsBranch struct {
	// actions block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/chaos_studio_experiment#actions ChaosStudioExperiment#actions}
	Actions interface{} `field:"required" json:"actions" yaml:"actions"`
	// The name of the branch.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/chaos_studio_experiment#name ChaosStudioExperiment#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

