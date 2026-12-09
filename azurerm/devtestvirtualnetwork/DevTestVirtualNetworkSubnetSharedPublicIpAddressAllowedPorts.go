// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package devtestvirtualnetwork


type DevTestVirtualNetworkSubnetSharedPublicIpAddressAllowedPorts struct {
	// The port on the Virtual Machine that the traffic will be sent to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_virtual_network#backend_port DevTestVirtualNetwork#backend_port}
	BackendPort *float64 `field:"optional" json:"backendPort" yaml:"backendPort"`
	// The transport protocol that the traffic will use.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_virtual_network#transport_protocol DevTestVirtualNetwork#transport_protocol}
	TransportProtocol *string `field:"optional" json:"transportProtocol" yaml:"transportProtocol"`
}

