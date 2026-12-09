// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package servicefabriccluster


type ServiceFabricClusterNodeType struct {
	// The Port used for the Client Endpoint for this Node Type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#client_endpoint_port ServiceFabricCluster#client_endpoint_port}
	ClientEndpointPort *float64 `field:"required" json:"clientEndpointPort" yaml:"clientEndpointPort"`
	// The Port used for the HTTP Endpoint for this Node Type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#http_endpoint_port ServiceFabricCluster#http_endpoint_port}
	HttpEndpointPort *float64 `field:"required" json:"httpEndpointPort" yaml:"httpEndpointPort"`
	// The number of nodes for this Node Type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#instance_count ServiceFabricCluster#instance_count}
	InstanceCount *float64 `field:"required" json:"instanceCount" yaml:"instanceCount"`
	// Whether this is the primary node type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#is_primary ServiceFabricCluster#is_primary}
	IsPrimary interface{} `field:"required" json:"isPrimary" yaml:"isPrimary"`
	// The name of the Node Type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#name ServiceFabricCluster#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// application_ports block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#application_ports ServiceFabricCluster#application_ports}
	ApplicationPorts *ServiceFabricClusterNodeTypeApplicationPorts `field:"optional" json:"applicationPorts" yaml:"applicationPorts"`
	// The capacity tags applied to the nodes in the node type, the cluster Resource Manager uses these tags to understand how much resource a node has.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#capacities ServiceFabricCluster#capacities}
	Capacities *map[string]*string `field:"optional" json:"capacities" yaml:"capacities"`
	// The Durability Level for this Node Type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#durability_level ServiceFabricCluster#durability_level}
	DurabilityLevel *string `field:"optional" json:"durabilityLevel" yaml:"durabilityLevel"`
	// ephemeral_ports block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#ephemeral_ports ServiceFabricCluster#ephemeral_ports}
	EphemeralPorts *ServiceFabricClusterNodeTypeEphemeralPorts `field:"optional" json:"ephemeralPorts" yaml:"ephemeralPorts"`
	// Whether this node type should only run stateless services.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#is_stateless ServiceFabricCluster#is_stateless}
	IsStateless interface{} `field:"optional" json:"isStateless" yaml:"isStateless"`
	// Whether this node type spans across Availability Zones.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#multiple_availability_zones ServiceFabricCluster#multiple_availability_zones}
	MultipleAvailabilityZones interface{} `field:"optional" json:"multipleAvailabilityZones" yaml:"multipleAvailabilityZones"`
	// The placement tags applied to nodes in the node type, which can be used to indicate where certain services (workload) should run.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#placement_properties ServiceFabricCluster#placement_properties}
	PlacementProperties *map[string]*string `field:"optional" json:"placementProperties" yaml:"placementProperties"`
	// The Port used for the Reverse Proxy Endpoint for this Node Type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#reverse_proxy_endpoint_port ServiceFabricCluster#reverse_proxy_endpoint_port}
	ReverseProxyEndpointPort *float64 `field:"optional" json:"reverseProxyEndpointPort" yaml:"reverseProxyEndpointPort"`
}

