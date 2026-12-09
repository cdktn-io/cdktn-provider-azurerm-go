// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package chaosstudioexperiment


type ChaosStudioExperimentSelectors struct {
	// A list of Chaos Studio Target IDs that should be part of this Selector.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/chaos_studio_experiment#chaos_studio_target_ids ChaosStudioExperiment#chaos_studio_target_ids}
	ChaosStudioTargetIds *[]*string `field:"required" json:"chaosStudioTargetIds" yaml:"chaosStudioTargetIds"`
	// The name of this Selector.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/chaos_studio_experiment#name ChaosStudioExperiment#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

