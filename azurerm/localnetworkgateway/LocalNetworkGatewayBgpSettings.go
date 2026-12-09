// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package localnetworkgateway


type LocalNetworkGatewayBgpSettings struct {
	// The BGP speaker's ASN.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/local_network_gateway#asn LocalNetworkGateway#asn}
	Asn *float64 `field:"required" json:"asn" yaml:"asn"`
	// The BGP peering address and BGP identifier of this BGP speaker.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/local_network_gateway#bgp_peering_address LocalNetworkGateway#bgp_peering_address}
	BgpPeeringAddress *string `field:"required" json:"bgpPeeringAddress" yaml:"bgpPeeringAddress"`
	// The weight added to routes learned from this BGP speaker.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/local_network_gateway#peer_weight LocalNetworkGateway#peer_weight}
	PeerWeight *float64 `field:"optional" json:"peerWeight" yaml:"peerWeight"`
}

