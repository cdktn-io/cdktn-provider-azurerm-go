// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datafactoryintegrationruntimeazuressis


type DataFactoryIntegrationRuntimeAzureSsisCopyComputeScale struct {
	// The data integration unit number setting reserved for copy activity execution.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_integration_runtime_azure_ssis#data_integration_unit DataFactoryIntegrationRuntimeAzureSsis#data_integration_unit}
	DataIntegrationUnit *float64 `field:"optional" json:"dataIntegrationUnit" yaml:"dataIntegrationUnit"`
	// The time to live (in minutes) setting of integration runtime which will execute copy activity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_integration_runtime_azure_ssis#time_to_live DataFactoryIntegrationRuntimeAzureSsis#time_to_live}
	TimeToLive *float64 `field:"optional" json:"timeToLive" yaml:"timeToLive"`
}

