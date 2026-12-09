// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package servicefabriccluster


type ServiceFabricClusterReverseProxyCertificate struct {
	// The Thumbprint of the Certificate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#thumbprint ServiceFabricCluster#thumbprint}
	Thumbprint *string `field:"required" json:"thumbprint" yaml:"thumbprint"`
	// The X509 Store where the Certificate Exists, such as `My`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#x509_store_name ServiceFabricCluster#x509_store_name}
	X509StoreName *string `field:"required" json:"x509StoreName" yaml:"x509StoreName"`
	// The Secondary Thumbprint of the Certificate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#thumbprint_secondary ServiceFabricCluster#thumbprint_secondary}
	ThumbprintSecondary *string `field:"optional" json:"thumbprintSecondary" yaml:"thumbprintSecondary"`
}

