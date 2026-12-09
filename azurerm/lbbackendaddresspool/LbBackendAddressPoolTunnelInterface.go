// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lbbackendaddresspool


type LbBackendAddressPoolTunnelInterface struct {
	// The unique identifier of this Gateway Load Balancer Tunnel Interface.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_backend_address_pool#identifier LbBackendAddressPool#identifier}
	Identifier *float64 `field:"required" json:"identifier" yaml:"identifier"`
	// The port number that this Gateway Load Balancer Tunnel Interface listens to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_backend_address_pool#port LbBackendAddressPool#port}
	Port *float64 `field:"required" json:"port" yaml:"port"`
	// The protocol used for this Gateway Load Balancer Tunnel Interface.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_backend_address_pool#protocol LbBackendAddressPool#protocol}
	Protocol *string `field:"required" json:"protocol" yaml:"protocol"`
	// The traffic type of this Gateway Load Balancer Tunnel Interface.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_backend_address_pool#type LbBackendAddressPool#type}
	Type *string `field:"required" json:"type" yaml:"type"`
}

