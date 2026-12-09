// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetescluster


type KubernetesClusterMaintenanceWindowAllowed struct {
	// A day in a week.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#day KubernetesCluster#day}
	Day *string `field:"required" json:"day" yaml:"day"`
	// An array of hour slots in a day.
	//
	// For example, specifying `1` will allow maintenance from 1:00am to 2:00am. Specifying `1`, `2` will allow maintenance from 1:00am to 3:00am.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#hours KubernetesCluster#hours}
	Hours *[]*float64 `field:"required" json:"hours" yaml:"hours"`
}

