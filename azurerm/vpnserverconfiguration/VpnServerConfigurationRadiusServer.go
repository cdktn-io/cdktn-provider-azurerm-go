// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package vpnserverconfiguration


type VpnServerConfigurationRadiusServer struct {
	// The Address of the Radius Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_server_configuration#address VpnServerConfiguration#address}
	Address *string `field:"required" json:"address" yaml:"address"`
	// The Score of the Radius Server determines the priority of the server. Ranges from 1 to 30.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_server_configuration#score VpnServerConfiguration#score}
	Score *float64 `field:"required" json:"score" yaml:"score"`
	// The Secret used to communicate with the Radius Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_server_configuration#secret VpnServerConfiguration#secret}
	Secret *string `field:"required" json:"secret" yaml:"secret"`
}

