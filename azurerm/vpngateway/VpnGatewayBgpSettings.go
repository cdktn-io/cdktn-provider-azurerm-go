// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package vpngateway


type VpnGatewayBgpSettings struct {
	// The ASN of the BGP Speaker.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_gateway#asn VpnGateway#asn}
	Asn *float64 `field:"required" json:"asn" yaml:"asn"`
	// The weight added to Routes learned from this BGP Speaker.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_gateway#peer_weight VpnGateway#peer_weight}
	PeerWeight *float64 `field:"required" json:"peerWeight" yaml:"peerWeight"`
	// instance_0_bgp_peering_address block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_gateway#instance_0_bgp_peering_address VpnGateway#instance_0_bgp_peering_address}
	Instance0BgpPeeringAddress *VpnGatewayBgpSettingsInstance0BgpPeeringAddress `field:"optional" json:"instance0BgpPeeringAddress" yaml:"instance0BgpPeeringAddress"`
	// instance_1_bgp_peering_address block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_gateway#instance_1_bgp_peering_address VpnGateway#instance_1_bgp_peering_address}
	Instance1BgpPeeringAddress *VpnGatewayBgpSettingsInstance1BgpPeeringAddress `field:"optional" json:"instance1BgpPeeringAddress" yaml:"instance1BgpPeeringAddress"`
}

