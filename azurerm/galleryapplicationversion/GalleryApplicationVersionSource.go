// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package galleryapplicationversion


type GalleryApplicationVersionSource struct {
	// The Storage Blob URI of the source application package.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#media_link GalleryApplicationVersion#media_link}
	MediaLink *string `field:"required" json:"mediaLink" yaml:"mediaLink"`
	// The Storage Blob URI of the default configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#default_configuration_link GalleryApplicationVersion#default_configuration_link}
	DefaultConfigurationLink *string `field:"optional" json:"defaultConfigurationLink" yaml:"defaultConfigurationLink"`
}

