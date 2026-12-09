// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sentinelmetadata


type SentinelMetadataSupport struct {
	// The type of support for content item.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_metadata#tier SentinelMetadata#tier}
	Tier *string `field:"required" json:"tier" yaml:"tier"`
	// The email address of the support contact.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_metadata#email SentinelMetadata#email}
	Email *string `field:"optional" json:"email" yaml:"email"`
	// The link for support help.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_metadata#link SentinelMetadata#link}
	Link *string `field:"optional" json:"link" yaml:"link"`
	// The name of the support contact.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_metadata#name SentinelMetadata#name}
	Name *string `field:"optional" json:"name" yaml:"name"`
}

