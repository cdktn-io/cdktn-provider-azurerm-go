// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package vpnsite


type VpnSiteLinkBgp struct {
	// The BGP speaker's ASN.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_site#asn VpnSite#asn}
	Asn *float64 `field:"required" json:"asn" yaml:"asn"`
	// The BGP peering IP address.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_site#peering_address VpnSite#peering_address}
	PeeringAddress *string `field:"required" json:"peeringAddress" yaml:"peeringAddress"`
}

