// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datafactorydatasetsnowflake


type DataFactoryDatasetSnowflakeSchemaColumn struct {
	// The name of the column.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_dataset_snowflake#name DataFactoryDatasetSnowflake#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The total number of digits allowed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_dataset_snowflake#precision DataFactoryDatasetSnowflake#precision}
	Precision *float64 `field:"optional" json:"precision" yaml:"precision"`
	// The number of digits allowed to the right of the decimal point.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_dataset_snowflake#scale DataFactoryDatasetSnowflake#scale}
	Scale *float64 `field:"optional" json:"scale" yaml:"scale"`
	// Type of the column. These values are case sensitive.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_dataset_snowflake#type DataFactoryDatasetSnowflake#type}
	Type *string `field:"optional" json:"type" yaml:"type"`
}

