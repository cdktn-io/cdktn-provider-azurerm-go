// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datafactoryintegrationruntimeazuressis


type DataFactoryIntegrationRuntimeAzureSsisPipelineExternalComputeScale struct {
	// The number of the external nodes, which should be greater than `0` and less than `11`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_integration_runtime_azure_ssis#number_of_external_nodes DataFactoryIntegrationRuntimeAzureSsis#number_of_external_nodes}
	NumberOfExternalNodes *float64 `field:"optional" json:"numberOfExternalNodes" yaml:"numberOfExternalNodes"`
	// The number of the pipeline nodes, which should be greater than `0` and less than `11`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_integration_runtime_azure_ssis#number_of_pipeline_nodes DataFactoryIntegrationRuntimeAzureSsis#number_of_pipeline_nodes}
	NumberOfPipelineNodes *float64 `field:"optional" json:"numberOfPipelineNodes" yaml:"numberOfPipelineNodes"`
	// The time to live (in minutes) setting of integration runtime which will execute copy activity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_integration_runtime_azure_ssis#time_to_live DataFactoryIntegrationRuntimeAzureSsis#time_to_live}
	TimeToLive *float64 `field:"optional" json:"timeToLive" yaml:"timeToLive"`
}

