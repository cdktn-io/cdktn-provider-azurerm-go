// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetescluster


type KubernetesClusterMaintenanceWindowAutoUpgradeNotAllowed struct {
	// The end of a time span, formatted as an RFC3339 string.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#end KubernetesCluster#end}
	End *string `field:"required" json:"end" yaml:"end"`
	// The start of a time span, formatted as an RFC3339 string.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#start KubernetesCluster#start}
	Start *string `field:"required" json:"start" yaml:"start"`
}

