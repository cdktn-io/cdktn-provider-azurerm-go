// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sentinelmetadata


type SentinelMetadataCategory struct {
	// A list of domains for the solution content item.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_metadata#domains SentinelMetadata#domains}
	Domains *[]*string `field:"optional" json:"domains" yaml:"domains"`
	// A list of industry verticals for the solution content item.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_metadata#verticals SentinelMetadata#verticals}
	Verticals *[]*string `field:"optional" json:"verticals" yaml:"verticals"`
}

