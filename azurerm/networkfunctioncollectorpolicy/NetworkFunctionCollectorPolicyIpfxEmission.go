// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package networkfunctioncollectorpolicy


type NetworkFunctionCollectorPolicyIpfxEmission struct {
	// A list of emission destination types.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_function_collector_policy#destination_types NetworkFunctionCollectorPolicy#destination_types}
	DestinationTypes *[]*string `field:"required" json:"destinationTypes" yaml:"destinationTypes"`
}

