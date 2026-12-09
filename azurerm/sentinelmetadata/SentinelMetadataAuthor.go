// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sentinelmetadata


type SentinelMetadataAuthor struct {
	// The email address of the author contact.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_metadata#email SentinelMetadata#email}
	Email *string `field:"optional" json:"email" yaml:"email"`
	// The link for author/vendor page.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_metadata#link SentinelMetadata#link}
	Link *string `field:"optional" json:"link" yaml:"link"`
	// The name of the author, company or person.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_metadata#name SentinelMetadata#name}
	Name *string `field:"optional" json:"name" yaml:"name"`
}

