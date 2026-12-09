// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package servicefabricmanagedcluster


type ServiceFabricManagedClusterNodeTypeVmSecretsCertificates struct {
	// The certificate store on the Virtual Machine to which the certificate should be added.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#store ServiceFabricManagedCluster#store}
	Store *string `field:"required" json:"store" yaml:"store"`
	// The URL of a certificate that has been uploaded to Key Vault as a secret.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#url ServiceFabricManagedCluster#url}
	Url *string `field:"required" json:"url" yaml:"url"`
}

