// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package expressroutecircuit


type ExpressRouteCircuitSku struct {
	// The billing mode for bandwidth.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_circuit#family ExpressRouteCircuit#family}
	Family *string `field:"required" json:"family" yaml:"family"`
	// The service tier.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_circuit#tier ExpressRouteCircuit#tier}
	Tier *string `field:"required" json:"tier" yaml:"tier"`
}

