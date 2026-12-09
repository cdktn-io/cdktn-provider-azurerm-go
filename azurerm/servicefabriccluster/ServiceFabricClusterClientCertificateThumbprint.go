// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package servicefabriccluster


type ServiceFabricClusterClientCertificateThumbprint struct {
	// Whether the Client Certificate has Admin Access to the cluster.
	//
	// Non-admin clients can only perform read-only operations on the cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#is_admin ServiceFabricCluster#is_admin}
	IsAdmin interface{} `field:"required" json:"isAdmin" yaml:"isAdmin"`
	// The Thumbprint associated with the Client Certificate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#thumbprint ServiceFabricCluster#thumbprint}
	Thumbprint *string `field:"required" json:"thumbprint" yaml:"thumbprint"`
}

