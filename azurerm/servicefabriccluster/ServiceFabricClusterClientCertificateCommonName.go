// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package servicefabriccluster


type ServiceFabricClusterClientCertificateCommonName struct {
	// The common or subject name of the certificate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#common_name ServiceFabricCluster#common_name}
	CommonName *string `field:"required" json:"commonName" yaml:"commonName"`
	// Whether the Client Certificate has Admin Access to the cluster.
	//
	// Non-admin clients can only perform read-only operations on the cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#is_admin ServiceFabricCluster#is_admin}
	IsAdmin interface{} `field:"required" json:"isAdmin" yaml:"isAdmin"`
	// The Issuer Thumbprint of the Certificate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#issuer_thumbprint ServiceFabricCluster#issuer_thumbprint}
	IssuerThumbprint *string `field:"optional" json:"issuerThumbprint" yaml:"issuerThumbprint"`
}

