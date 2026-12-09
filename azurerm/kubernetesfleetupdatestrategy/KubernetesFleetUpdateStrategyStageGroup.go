// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetesfleetupdatestrategy


type KubernetesFleetUpdateStrategyStageGroup struct {
	// The name which should be used for this group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_fleet_update_strategy#name KubernetesFleetUpdateStrategy#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

