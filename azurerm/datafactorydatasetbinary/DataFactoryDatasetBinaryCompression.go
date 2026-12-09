// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datafactorydatasetbinary


type DataFactoryDatasetBinaryCompression struct {
	// The type of compression used during transport.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_dataset_binary#type DataFactoryDatasetBinary#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The level of compression.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_dataset_binary#level DataFactoryDatasetBinary#level}
	Level *string `field:"optional" json:"level" yaml:"level"`
}

