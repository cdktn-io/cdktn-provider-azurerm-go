// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sharedimage


type SharedImagePurchasePlan struct {
	// The Purchase Plan Name for this Shared Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#name SharedImage#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The Purchase Plan Product for this Gallery Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#product SharedImage#product}
	Product *string `field:"optional" json:"product" yaml:"product"`
	// The Purchase Plan Publisher for this Gallery Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#publisher SharedImage#publisher}
	Publisher *string `field:"optional" json:"publisher" yaml:"publisher"`
}

