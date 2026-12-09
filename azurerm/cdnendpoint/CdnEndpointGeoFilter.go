// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cdnendpoint


type CdnEndpointGeoFilter struct {
	// The Action of the Geo Filter.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#action CdnEndpoint#action}
	Action *string `field:"required" json:"action" yaml:"action"`
	// A List of two letter country codes (e.g. `US`, `GB`) to be associated with this Geo Filter.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#country_codes CdnEndpoint#country_codes}
	CountryCodes *[]*string `field:"required" json:"countryCodes" yaml:"countryCodes"`
	// The relative path applicable to geo filter.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#relative_path CdnEndpoint#relative_path}
	RelativePath *string `field:"required" json:"relativePath" yaml:"relativePath"`
}

