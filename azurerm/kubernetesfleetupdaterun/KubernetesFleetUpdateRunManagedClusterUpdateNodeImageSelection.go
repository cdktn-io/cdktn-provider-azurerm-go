// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetesfleetupdaterun


type KubernetesFleetUpdateRunManagedClusterUpdateNodeImageSelection struct {
	// The node image upgrade type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_fleet_update_run#type KubernetesFleetUpdateRun#type}
	Type *string `field:"required" json:"type" yaml:"type"`
}

