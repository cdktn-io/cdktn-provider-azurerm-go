// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualnetworkgateway


type VirtualNetworkGatewayVpnClientConfigurationRadiusServer struct {
	// The address of the Radius Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#address VirtualNetworkGateway#address}
	Address *string `field:"required" json:"address" yaml:"address"`
	// The score of the Radius Server determines the priority of the server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#score VirtualNetworkGateway#score}
	Score *float64 `field:"required" json:"score" yaml:"score"`
	// The secret that is used to communicate with the Radius Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#secret VirtualNetworkGateway#secret}
	Secret *string `field:"required" json:"secret" yaml:"secret"`
}

