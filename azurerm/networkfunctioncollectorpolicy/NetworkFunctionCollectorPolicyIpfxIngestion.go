// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package networkfunctioncollectorpolicy


type NetworkFunctionCollectorPolicyIpfxIngestion struct {
	// A list of ingestion source resource IDs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_function_collector_policy#source_resource_ids NetworkFunctionCollectorPolicy#source_resource_ids}
	SourceResourceIds *[]*string `field:"required" json:"sourceResourceIds" yaml:"sourceResourceIds"`
}

