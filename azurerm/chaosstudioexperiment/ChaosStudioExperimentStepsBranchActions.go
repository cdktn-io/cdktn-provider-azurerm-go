// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package chaosstudioexperiment


type ChaosStudioExperimentStepsBranchActions struct {
	// The type of action that should be added to the experiment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/chaos_studio_experiment#action_type ChaosStudioExperiment#action_type}
	ActionType *string `field:"required" json:"actionType" yaml:"actionType"`
	// An ISO8601 formatted string specifying the duration for a `delay` or `continuous` action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/chaos_studio_experiment#duration ChaosStudioExperiment#duration}
	Duration *string `field:"optional" json:"duration" yaml:"duration"`
	// A key-value map of additional parameters to configure the action.
	//
	// The values that are accepted by this depend on the `urn` i.e. the capability/fault that is applied.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/chaos_studio_experiment#parameters ChaosStudioExperiment#parameters}
	Parameters *map[string]*string `field:"optional" json:"parameters" yaml:"parameters"`
	// The name of the Selector to which this action should apply to.
	//
	// This must be specified if the `action_type` is `continuous` or `discrete`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/chaos_studio_experiment#selector_name ChaosStudioExperiment#selector_name}
	SelectorName *string `field:"optional" json:"selectorName" yaml:"selectorName"`
	// The Unique Resource Name of the action, this value is provided by the `azurerm_chaos_studio_capability` resource e.g. `azurerm_chaos_studio_capability.example.urn`. This must be specified if the `action_type` is `continuous` or `discrete`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/chaos_studio_experiment#urn ChaosStudioExperiment#urn}
	Urn *string `field:"optional" json:"urn" yaml:"urn"`
}

