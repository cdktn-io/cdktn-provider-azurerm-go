// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datafactoryintegrationruntimeazuressis


type DataFactoryIntegrationRuntimeAzureSsisExpressCustomSetupComponent struct {
	// The Component Name installed for the Azure-SSIS Integration Runtime.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_integration_runtime_azure_ssis#name DataFactoryIntegrationRuntimeAzureSsis#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// key_vault_license block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_integration_runtime_azure_ssis#key_vault_license DataFactoryIntegrationRuntimeAzureSsis#key_vault_license}
	KeyVaultLicense *DataFactoryIntegrationRuntimeAzureSsisExpressCustomSetupComponentKeyVaultLicense `field:"optional" json:"keyVaultLicense" yaml:"keyVaultLicense"`
	// The license used for the Component.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_integration_runtime_azure_ssis#license DataFactoryIntegrationRuntimeAzureSsis#license}
	License *string `field:"optional" json:"license" yaml:"license"`
}

