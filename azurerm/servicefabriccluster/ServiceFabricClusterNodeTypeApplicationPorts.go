// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package servicefabriccluster


type ServiceFabricClusterNodeTypeApplicationPorts struct {
	// The end of the Application Port Range on this Node Type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#end_port ServiceFabricCluster#end_port}
	EndPort *float64 `field:"required" json:"endPort" yaml:"endPort"`
	// The start of the Application Port Range on this Node Type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#start_port ServiceFabricCluster#start_port}
	StartPort *float64 `field:"required" json:"startPort" yaml:"startPort"`
}

