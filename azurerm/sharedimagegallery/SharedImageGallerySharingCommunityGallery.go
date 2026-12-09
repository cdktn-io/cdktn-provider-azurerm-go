// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sharedimagegallery


type SharedImageGallerySharingCommunityGallery struct {
	// The End User Licence Agreement for the Shared Image Gallery.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_gallery#eula SharedImageGallery#eula}
	Eula *string `field:"required" json:"eula" yaml:"eula"`
	// Prefix of the community public name for the Shared Image Gallery.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_gallery#prefix SharedImageGallery#prefix}
	Prefix *string `field:"required" json:"prefix" yaml:"prefix"`
	// Email of the publisher for the Shared Image Gallery.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_gallery#publisher_email SharedImageGallery#publisher_email}
	PublisherEmail *string `field:"required" json:"publisherEmail" yaml:"publisherEmail"`
	// URI of the publisher for the Shared Image Gallery.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_gallery#publisher_uri SharedImageGallery#publisher_uri}
	PublisherUri *string `field:"required" json:"publisherUri" yaml:"publisherUri"`
}

