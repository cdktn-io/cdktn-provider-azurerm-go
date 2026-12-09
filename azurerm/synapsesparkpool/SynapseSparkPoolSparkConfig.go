// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package synapsesparkpool


type SynapseSparkPoolSparkConfig struct {
	// The contents of a spark configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_spark_pool#content SynapseSparkPool#content}
	Content *string `field:"required" json:"content" yaml:"content"`
	// The name of the file where the spark configuration `content` will be stored.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_spark_pool#filename SynapseSparkPool#filename}
	Filename *string `field:"required" json:"filename" yaml:"filename"`
}

