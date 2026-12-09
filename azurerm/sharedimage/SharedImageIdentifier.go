// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sharedimage


type SharedImageIdentifier struct {
	// The Offer Name for this Shared Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#offer SharedImage#offer}
	Offer *string `field:"required" json:"offer" yaml:"offer"`
	// The Publisher Name for this Gallery Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#publisher SharedImage#publisher}
	Publisher *string `field:"required" json:"publisher" yaml:"publisher"`
	// The Name of the SKU for this Gallery Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#sku SharedImage#sku}
	Sku *string `field:"required" json:"sku" yaml:"sku"`
}

