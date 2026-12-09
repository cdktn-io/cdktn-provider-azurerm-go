// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package vpnsite


type VpnSiteO365PolicyTrafficCategory struct {
	// Whether allow endpoint is enabled.
	//
	// The `Allow` endpoint is required for connectivity to specific O365 services and features, but are not as sensitive to network performance and latency as other endpoint types.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_site#allow_endpoint_enabled VpnSite#allow_endpoint_enabled}
	AllowEndpointEnabled interface{} `field:"optional" json:"allowEndpointEnabled" yaml:"allowEndpointEnabled"`
	// Whether default endpoint is enabled.
	//
	// The `Default` endpoint represents O365 services and dependencies that do not require any optimization, and can be treated by customer networks as normal Internet bound traffic.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_site#default_endpoint_enabled VpnSite#default_endpoint_enabled}
	DefaultEndpointEnabled interface{} `field:"optional" json:"defaultEndpointEnabled" yaml:"defaultEndpointEnabled"`
	// Whether optimize endpoint is enabled.
	//
	// The `Optimize` endpoint is required for connectivity to every O365 service and represents the O365 scenario that is the most sensitive to network performance, latency, and availability.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_site#optimize_endpoint_enabled VpnSite#optimize_endpoint_enabled}
	OptimizeEndpointEnabled interface{} `field:"optional" json:"optimizeEndpointEnabled" yaml:"optimizeEndpointEnabled"`
}

