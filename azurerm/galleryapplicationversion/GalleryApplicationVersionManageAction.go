// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package galleryapplicationversion


type GalleryApplicationVersionManageAction struct {
	// The command to install the Gallery Application.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#install GalleryApplicationVersion#install}
	Install *string `field:"required" json:"install" yaml:"install"`
	// The command to remove the Gallery Application.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#remove GalleryApplicationVersion#remove}
	Remove *string `field:"required" json:"remove" yaml:"remove"`
	// The command to update the Gallery Application.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#update GalleryApplicationVersion#update}
	Update *string `field:"optional" json:"update" yaml:"update"`
}

