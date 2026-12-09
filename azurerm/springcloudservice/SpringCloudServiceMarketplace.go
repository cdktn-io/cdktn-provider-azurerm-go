// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package springcloudservice


type SpringCloudServiceMarketplace struct {
	// The plan ID of the 3rd Party Artifact that is being procured.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_service#plan SpringCloudService#plan}
	Plan *string `field:"required" json:"plan" yaml:"plan"`
	// The 3rd Party artifact that is being procured.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_service#product SpringCloudService#product}
	Product *string `field:"required" json:"product" yaml:"product"`
	// The publisher ID of the 3rd Party Artifact that is being procured.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_service#publisher SpringCloudService#publisher}
	Publisher *string `field:"required" json:"publisher" yaml:"publisher"`
}

