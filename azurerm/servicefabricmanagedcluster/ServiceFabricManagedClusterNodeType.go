// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package servicefabricmanagedcluster


type ServiceFabricManagedClusterNodeType struct {
	// Sets the port range available for applications. Format is `<from_port>-<to_port>`, for example `10000-20000`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#application_port_range ServiceFabricManagedCluster#application_port_range}
	ApplicationPortRange *string `field:"required" json:"applicationPortRange" yaml:"applicationPortRange"`
	// The size of the data disk in gigabytes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#data_disk_size_gb ServiceFabricManagedCluster#data_disk_size_gb}
	DataDiskSizeGb *float64 `field:"required" json:"dataDiskSizeGb" yaml:"dataDiskSizeGb"`
	// Sets the port range available for the OS.
	//
	// Format is `<from_port>-<to_port>`, for example `10000-20000`. There has to be at least 255 ports available and cannot overlap with `application_port_range`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#ephemeral_port_range ServiceFabricManagedCluster#ephemeral_port_range}
	EphemeralPortRange *string `field:"required" json:"ephemeralPortRange" yaml:"ephemeralPortRange"`
	// The name which should be used for this node type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#name ServiceFabricManagedCluster#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The offer type of the marketplace image cluster VMs will use.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#vm_image_offer ServiceFabricManagedCluster#vm_image_offer}
	VmImageOffer *string `field:"required" json:"vmImageOffer" yaml:"vmImageOffer"`
	// The publisher of the marketplace image cluster VMs will use.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#vm_image_publisher ServiceFabricManagedCluster#vm_image_publisher}
	VmImagePublisher *string `field:"required" json:"vmImagePublisher" yaml:"vmImagePublisher"`
	// The SKU of the marketplace image cluster VMs will use.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#vm_image_sku ServiceFabricManagedCluster#vm_image_sku}
	VmImageSku *string `field:"required" json:"vmImageSku" yaml:"vmImageSku"`
	// The version of the marketplace image cluster VMs will use.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#vm_image_version ServiceFabricManagedCluster#vm_image_version}
	VmImageVersion *string `field:"required" json:"vmImageVersion" yaml:"vmImageVersion"`
	// The number of instances this node type will launch.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#vm_instance_count ServiceFabricManagedCluster#vm_instance_count}
	VmInstanceCount *float64 `field:"required" json:"vmInstanceCount" yaml:"vmInstanceCount"`
	// The size of the instances in this node type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#vm_size ServiceFabricManagedCluster#vm_size}
	VmSize *string `field:"required" json:"vmSize" yaml:"vmSize"`
	// A list of key/value pairs used to set capacity tags for this node type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#capacities ServiceFabricManagedCluster#capacities}
	Capacities *map[string]*string `field:"optional" json:"capacities" yaml:"capacities"`
	// The type of the disk to use for storing data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#data_disk_type ServiceFabricManagedCluster#data_disk_type}
	DataDiskType *string `field:"optional" json:"dataDiskType" yaml:"dataDiskType"`
	// If set the node type can be composed of multiple placement groups.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#multiple_placement_groups_enabled ServiceFabricManagedCluster#multiple_placement_groups_enabled}
	MultiplePlacementGroupsEnabled interface{} `field:"optional" json:"multiplePlacementGroupsEnabled" yaml:"multiplePlacementGroupsEnabled"`
	// A list of placement tags that can be used to indicate where services should run.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#placement_properties ServiceFabricManagedCluster#placement_properties}
	PlacementProperties *map[string]*string `field:"optional" json:"placementProperties" yaml:"placementProperties"`
	// If set to true, system services will run on this node type.
	//
	// Only one node type should be marked as primary. Primary node type cannot be deleted or changed once they're created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#primary ServiceFabricManagedCluster#primary}
	Primary interface{} `field:"optional" json:"primary" yaml:"primary"`
	// If set to true, only stateless workloads can run on this node type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#stateless ServiceFabricManagedCluster#stateless}
	Stateless interface{} `field:"optional" json:"stateless" yaml:"stateless"`
	// vm_secrets block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_managed_cluster#vm_secrets ServiceFabricManagedCluster#vm_secrets}
	VmSecrets interface{} `field:"optional" json:"vmSecrets" yaml:"vmSecrets"`
}

