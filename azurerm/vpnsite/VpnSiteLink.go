// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package vpnsite


type VpnSiteLink struct {
	// The name which should be used for this VPN Site Link.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_site#name VpnSite#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// bgp block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_site#bgp VpnSite#bgp}
	Bgp *VpnSiteLinkBgp `field:"optional" json:"bgp" yaml:"bgp"`
	// The FQDN of this VPN Site Link.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_site#fqdn VpnSite#fqdn}
	Fqdn *string `field:"optional" json:"fqdn" yaml:"fqdn"`
	// The IP address of this VPN Site Link.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_site#ip_address VpnSite#ip_address}
	IpAddress *string `field:"optional" json:"ipAddress" yaml:"ipAddress"`
	// The name of the physical link at the VPN Site. Example: `ATT`, `Verizon`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_site#provider_name VpnSite#provider_name}
	ProviderName *string `field:"optional" json:"providerName" yaml:"providerName"`
	// The speed of the VPN device at the branch location in unit of mbps.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_site#speed_in_mbps VpnSite#speed_in_mbps}
	SpeedInMbps *float64 `field:"optional" json:"speedInMbps" yaml:"speedInMbps"`
}

