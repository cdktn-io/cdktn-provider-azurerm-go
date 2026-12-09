// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package springcloudservice


type SpringCloudServiceContainerRegistry struct {
	// The name of the container registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_service#name SpringCloudService#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The password of the container registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_service#password SpringCloudService#password}
	Password *string `field:"required" json:"password" yaml:"password"`
	// The login server of the container registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_service#server SpringCloudService#server}
	Server *string `field:"required" json:"server" yaml:"server"`
	// The username of the container registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_service#username SpringCloudService#username}
	Username *string `field:"required" json:"username" yaml:"username"`
}

