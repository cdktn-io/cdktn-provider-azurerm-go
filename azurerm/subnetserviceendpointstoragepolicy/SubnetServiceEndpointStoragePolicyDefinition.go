// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package subnetserviceendpointstoragepolicy


type SubnetServiceEndpointStoragePolicyDefinition struct {
	// The name which should be used for this Subnet Service Endpoint Storage Policy Definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet_service_endpoint_storage_policy#name SubnetServiceEndpointStoragePolicy#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// A list of resources or aliases that this Subnet Service Endpoint Storage Policy Definition applies to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet_service_endpoint_storage_policy#service_resources SubnetServiceEndpointStoragePolicy#service_resources}
	ServiceResources *[]*string `field:"required" json:"serviceResources" yaml:"serviceResources"`
	// The description of this Subnet Service Endpoint Storage Policy Definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet_service_endpoint_storage_policy#description SubnetServiceEndpointStoragePolicy#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The type of service resources.
	//
	// When the `service_resources` property contains resource IDs, this property must be `Microsoft.Storage`. When the `service_resources` property contains Aliases, this property must be `Global`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet_service_endpoint_storage_policy#service SubnetServiceEndpointStoragePolicy#service}
	Service *string `field:"optional" json:"service" yaml:"service"`
}

