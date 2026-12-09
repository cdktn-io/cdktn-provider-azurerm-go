// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualnetworkgateway


type VirtualNetworkGatewayVpnClientConfigurationRevokedCertificate struct {
	// The name of the certificate resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#name VirtualNetworkGateway#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The public data of the certificate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#thumbprint VirtualNetworkGateway#thumbprint}
	Thumbprint *string `field:"required" json:"thumbprint" yaml:"thumbprint"`
}

