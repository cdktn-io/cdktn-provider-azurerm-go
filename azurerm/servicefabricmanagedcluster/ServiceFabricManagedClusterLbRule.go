// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package servicefabricmanagedcluster


type ServiceFabricManagedClusterLbRule struct {
	// LB Backend port.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#backend_port ServiceFabricManagedCluster#backend_port}
	BackendPort *float64 `field:"required" json:"backendPort" yaml:"backendPort"`
	// LB Frontend port.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#frontend_port ServiceFabricManagedCluster#frontend_port}
	FrontendPort *float64 `field:"required" json:"frontendPort" yaml:"frontendPort"`
	// Protocol for the probe.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#probe_protocol ServiceFabricManagedCluster#probe_protocol}
	ProbeProtocol *string `field:"required" json:"probeProtocol" yaml:"probeProtocol"`
	// The transport protocol used in this rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#protocol ServiceFabricManagedCluster#protocol}
	Protocol *string `field:"required" json:"protocol" yaml:"protocol"`
	// Path for the probe to check, when probe protocol is set to `http`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#probe_request_path ServiceFabricManagedCluster#probe_request_path}
	ProbeRequestPath *string `field:"optional" json:"probeRequestPath" yaml:"probeRequestPath"`
}

