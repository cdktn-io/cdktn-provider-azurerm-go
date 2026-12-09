// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package synapsesparkpool


type SynapseSparkPoolAutoScale struct {
	// The maximum number of nodes the Spark Pool can support.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_spark_pool#max_node_count SynapseSparkPool#max_node_count}
	MaxNodeCount *float64 `field:"required" json:"maxNodeCount" yaml:"maxNodeCount"`
	// The minimum number of nodes the Spark Pool can support.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_spark_pool#min_node_count SynapseSparkPool#min_node_count}
	MinNodeCount *float64 `field:"required" json:"minNodeCount" yaml:"minNodeCount"`
}

