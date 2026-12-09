// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package resourcedeploymentscriptazurecli


type ResourceDeploymentScriptAzureCliContainer struct {
	// Container Group name, if not specified then the name will get auto-generated.
	//
	// For more information, refer to the [Container Configuration](https://learn.microsoft.com/rest/api/resources/deployment-scripts/create?tabs=HTTP#containerconfiguration) documentation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/resource_deployment_script_azure_cli#container_group_name ResourceDeploymentScriptAzureCli#container_group_name}
	ContainerGroupName *string `field:"optional" json:"containerGroupName" yaml:"containerGroupName"`
}

