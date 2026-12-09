// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datafactorydatasethttp


type DataFactoryDatasetHttpSchemaColumn struct {
	// The name of the column.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_dataset_http#name DataFactoryDatasetHttp#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The description of the column.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_dataset_http#description DataFactoryDatasetHttp#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Type of the column. These values are case sensitive.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_dataset_http#type DataFactoryDatasetHttp#type}
	Type *string `field:"optional" json:"type" yaml:"type"`
}

