// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cdnfrontdoorcustomdomain


type CdnFrontdoorCustomDomainTlsCipherSuiteCustomCiphers struct {
	// A set of TLS 1.2 cipher suites.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_custom_domain#tls12 CdnFrontdoorCustomDomain#tls12}
	Tls12 *[]*string `field:"optional" json:"tls12" yaml:"tls12"`
	// A set of TLS 1.3 cipher suites.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_custom_domain#tls13 CdnFrontdoorCustomDomain#tls13}
	Tls13 *[]*string `field:"optional" json:"tls13" yaml:"tls13"`
}

