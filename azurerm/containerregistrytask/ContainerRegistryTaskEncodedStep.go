// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerregistrytask


type ContainerRegistryTaskEncodedStep struct {
	// The (optionally base64 encoded) content of the build template.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#task_content ContainerRegistryTask#task_content}
	TaskContent *string `field:"required" json:"taskContent" yaml:"taskContent"`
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
	// The (optionally base64 encoded) content of the build parameters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#value_content ContainerRegistryTask#value_content}
	ValueContent *string `field:"optional" json:"valueContent" yaml:"valueContent"`
	// A map of values that can be passed when running a task.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#values ContainerRegistryTask#values}
	Values *map[string]*string `field:"optional" json:"values" yaml:"values"`
}

