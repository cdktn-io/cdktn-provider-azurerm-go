// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetesfleetupdatestrategy


type KubernetesFleetUpdateStrategyStage struct {
	// group block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_fleet_update_strategy#group KubernetesFleetUpdateStrategy#group}
	Group interface{} `field:"required" json:"group" yaml:"group"`
	// The name which should be used for this stage.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_fleet_update_strategy#name KubernetesFleetUpdateStrategy#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The time in seconds to wait at the end of this stage before starting the next one.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_fleet_update_strategy#after_stage_wait_in_seconds KubernetesFleetUpdateStrategy#after_stage_wait_in_seconds}
	AfterStageWaitInSeconds *float64 `field:"optional" json:"afterStageWaitInSeconds" yaml:"afterStageWaitInSeconds"`
}

