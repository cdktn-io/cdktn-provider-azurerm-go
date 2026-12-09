// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerregistrytask


type ContainerRegistryTaskFileStep struct {
	// The task template file path relative to the source context.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#task_file_path ContainerRegistryTask#task_file_path}
	TaskFilePath *string `field:"required" json:"taskFilePath" yaml:"taskFilePath"`
	// The token (Git PAT or SAS token of Storage Account blob) associated with the context for this step.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#context_access_token ContainerRegistryTask#context_access_token}
	ContextAccessToken *string `field:"optional" json:"contextAccessToken" yaml:"contextAccessToken"`
	// The URL (absolute or relative) of the source context for this step.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#context_path ContainerRegistryTask#context_path}
	ContextPath *string `field:"optional" json:"contextPath" yaml:"contextPath"`
	// A map of secret values that can be passed when running a task.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#secret_values ContainerRegistryTask#secret_values}
	SecretValues *map[string]*string `field:"optional" json:"secretValues" yaml:"secretValues"`
	// The parameters file path relative to the source context.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#value_file_path ContainerRegistryTask#value_file_path}
	ValueFilePath *string `field:"optional" json:"valueFilePath" yaml:"valueFilePath"`
	// A map of values that can be passed when running a task.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#values ContainerRegistryTask#values}
	Values *map[string]*string `field:"optional" json:"values" yaml:"values"`
}

