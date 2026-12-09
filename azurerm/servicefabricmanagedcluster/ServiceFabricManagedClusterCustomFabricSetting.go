// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package servicefabricmanagedcluster


type ServiceFabricManagedClusterCustomFabricSetting struct {
	// Parameter name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#parameter ServiceFabricManagedCluster#parameter}
	Parameter *string `field:"required" json:"parameter" yaml:"parameter"`
	// Section name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#section ServiceFabricManagedCluster#section}
	Section *string `field:"required" json:"section" yaml:"section"`
	// Parameter value.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#value ServiceFabricManagedCluster#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

