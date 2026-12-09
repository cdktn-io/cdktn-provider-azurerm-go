// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package springcloudgateway


type SpringCloudGatewayApiMetadata struct {
	// Detailed description of the APIs available on the Gateway instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway#description SpringCloudGateway#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Location of additional documentation for the APIs available on the Gateway instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway#documentation_url SpringCloudGateway#documentation_url}
	DocumentationUrl *string `field:"optional" json:"documentationUrl" yaml:"documentationUrl"`
	// Base URL that API consumers will use to access APIs on the Gateway instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway#server_url SpringCloudGateway#server_url}
	ServerUrl *string `field:"optional" json:"serverUrl" yaml:"serverUrl"`
	// The title describing the context of the APIs available on the Gateway instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway#title SpringCloudGateway#title}
	Title *string `field:"optional" json:"title" yaml:"title"`
	// The version of APIs available on this Gateway instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway#version SpringCloudGateway#version}
	Version *string `field:"optional" json:"version" yaml:"version"`
}

