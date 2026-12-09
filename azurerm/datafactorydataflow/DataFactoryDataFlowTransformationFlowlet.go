// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datafactorydataflow


type DataFactoryDataFlowTransformationFlowlet struct {
	// The name for the Data Factory Flowlet.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_data_flow#name DataFactoryDataFlow#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The reference data flow parameters from dataset.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_data_flow#dataset_parameters DataFactoryDataFlow#dataset_parameters}
	DatasetParameters *string `field:"optional" json:"datasetParameters" yaml:"datasetParameters"`
	// A map of parameters to associate with the Data Factory Flowlet.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_data_flow#parameters DataFactoryDataFlow#parameters}
	Parameters *map[string]*string `field:"optional" json:"parameters" yaml:"parameters"`
}

