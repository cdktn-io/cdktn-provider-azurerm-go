// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sharedimagegallery


type SharedImageGallerySharing struct {
	// The permission of the Shared Image Gallery when sharing.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_gallery#permission SharedImageGallery#permission}
	Permission *string `field:"required" json:"permission" yaml:"permission"`
	// community_gallery block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_gallery#community_gallery SharedImageGallery#community_gallery}
	CommunityGallery *SharedImageGallerySharingCommunityGallery `field:"optional" json:"communityGallery" yaml:"communityGallery"`
}

