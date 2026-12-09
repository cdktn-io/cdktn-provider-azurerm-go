// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetesfleetupdaterun


type KubernetesFleetUpdateRunManagedClusterUpdateUpgrade struct {
	// The type of upgrade to perform.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_fleet_update_run#type KubernetesFleetUpdateRun#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The Kubernetes version to upgrade the member clusters to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_fleet_update_run#kubernetes_version KubernetesFleetUpdateRun#kubernetes_version}
	KubernetesVersion *string `field:"optional" json:"kubernetesVersion" yaml:"kubernetesVersion"`
}

