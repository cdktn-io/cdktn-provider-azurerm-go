// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package redhatopenshiftcluster


type RedhatOpenshiftClusterApiServerProfile struct {
	// Cluster API server visibility.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redhat_openshift_cluster#visibility RedhatOpenshiftCluster#visibility}
	Visibility *string `field:"required" json:"visibility" yaml:"visibility"`
}

