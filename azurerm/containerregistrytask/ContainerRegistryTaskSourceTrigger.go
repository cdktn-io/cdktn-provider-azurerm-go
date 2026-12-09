// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerregistrytask


type ContainerRegistryTaskSourceTrigger struct {
	// A list of source events corresponding to the trigger.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#events ContainerRegistryTask#events}
	Events *[]*string `field:"required" json:"events" yaml:"events"`
	// The name which should be used for this trigger.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#name ContainerRegistryTask#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The full URL to the source code repository.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#repository_url ContainerRegistryTask#repository_url}
	RepositoryUrl *string `field:"required" json:"repositoryUrl" yaml:"repositoryUrl"`
	// The type of the source control service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#source_type ContainerRegistryTask#source_type}
	SourceType *string `field:"required" json:"sourceType" yaml:"sourceType"`
	// authentication block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#authentication ContainerRegistryTask#authentication}
	Authentication *ContainerRegistryTaskSourceTriggerAuthentication `field:"optional" json:"authentication" yaml:"authentication"`
	// The branch name of the source code.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#branch ContainerRegistryTask#branch}
	Branch *string `field:"optional" json:"branch" yaml:"branch"`
	// Whether the trigger should be enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#enabled ContainerRegistryTask#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
}

