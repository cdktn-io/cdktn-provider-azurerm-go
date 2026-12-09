// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package servicefabricmanagedcluster


type ServiceFabricManagedClusterAuthenticationCertificate struct {
	// The thumbprint of the certificate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#thumbprint ServiceFabricManagedCluster#thumbprint}
	Thumbprint *string `field:"required" json:"thumbprint" yaml:"thumbprint"`
	// The type of the certificate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#type ServiceFabricManagedCluster#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The certificate's CN.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#common_name ServiceFabricManagedCluster#common_name}
	CommonName *string `field:"optional" json:"commonName" yaml:"commonName"`
}

