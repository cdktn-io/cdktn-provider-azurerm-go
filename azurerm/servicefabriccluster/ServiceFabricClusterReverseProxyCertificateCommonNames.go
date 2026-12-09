// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package servicefabriccluster


type ServiceFabricClusterReverseProxyCertificateCommonNames struct {
	// common_names block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#common_names ServiceFabricCluster#common_names}
	CommonNames interface{} `field:"required" json:"commonNames" yaml:"commonNames"`
	// The X509 Store where the Certificate Exists, such as `My`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#x509_store_name ServiceFabricCluster#x509_store_name}
	X509StoreName *string `field:"required" json:"x509StoreName" yaml:"x509StoreName"`
}

