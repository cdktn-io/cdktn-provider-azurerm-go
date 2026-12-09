// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerregistrytask


type ContainerRegistryTaskDockerStep struct {
	// The token (Git PAT or SAS token of Storage Account blob) associated with the context for this step.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#context_access_token ContainerRegistryTask#context_access_token}
	ContextAccessToken *string `field:"required" json:"contextAccessToken" yaml:"contextAccessToken"`
	// The URL (absolute or relative) of the source context for this step.
	//
	// If the context is a URL you can reference a specific branch or folder via `#branch:folder`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#context_path ContainerRegistryTask#context_path}
	ContextPath *string `field:"required" json:"contextPath" yaml:"contextPath"`
	// The Dockerfile path relative to the source context.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#dockerfile_path ContainerRegistryTask#dockerfile_path}
	DockerfilePath *string `field:"required" json:"dockerfilePath" yaml:"dockerfilePath"`
	// A map of arguments to be used when executing this step.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#arguments ContainerRegistryTask#arguments}
	Arguments *map[string]*string `field:"optional" json:"arguments" yaml:"arguments"`
	// Whether the image cache should be enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#cache_enabled ContainerRegistryTask#cache_enabled}
	CacheEnabled interface{} `field:"optional" json:"cacheEnabled" yaml:"cacheEnabled"`
	// A list of fully qualified image names including the repository and tag.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#image_names ContainerRegistryTask#image_names}
	ImageNames *[]*string `field:"optional" json:"imageNames" yaml:"imageNames"`
	// Whether the image built should be pushed to the registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#push_enabled ContainerRegistryTask#push_enabled}
	PushEnabled interface{} `field:"optional" json:"pushEnabled" yaml:"pushEnabled"`
	// A map of *secret* arguments to be used when executing this step.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#secret_arguments ContainerRegistryTask#secret_arguments}
	SecretArguments *map[string]*string `field:"optional" json:"secretArguments" yaml:"secretArguments"`
	// The name of the target build stage for the docker build.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#target ContainerRegistryTask#target}
	Target *string `field:"optional" json:"target" yaml:"target"`
}

