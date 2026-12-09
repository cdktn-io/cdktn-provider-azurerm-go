// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package springcloudservice


type SpringCloudServiceDefaultBuildService struct {
	// The name of the container registry used in the default build service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_service#container_registry_name SpringCloudService#container_registry_name}
	ContainerRegistryName *string `field:"optional" json:"containerRegistryName" yaml:"containerRegistryName"`
}

