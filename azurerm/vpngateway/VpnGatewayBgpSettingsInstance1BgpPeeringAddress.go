// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package vpngateway


type VpnGatewayBgpSettingsInstance1BgpPeeringAddress struct {
	// A list of custom BGP peering addresses to assign to this instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_gateway#custom_ips VpnGateway#custom_ips}
	CustomIps *[]*string `field:"required" json:"customIps" yaml:"customIps"`
}

