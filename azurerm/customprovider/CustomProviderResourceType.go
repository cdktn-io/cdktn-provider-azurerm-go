// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package customprovider


type CustomProviderResourceType struct {
	// The endpoint of the route definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/custom_provider#endpoint CustomProvider#endpoint}
	Endpoint *string `field:"required" json:"endpoint" yaml:"endpoint"`
	// The name of the route definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/custom_provider#name CustomProvider#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The routing type that is supported for the resource request.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/custom_provider#routing_type CustomProvider#routing_type}
	RoutingType *string `field:"optional" json:"routingType" yaml:"routingType"`
}

