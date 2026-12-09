// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerregistrytask


type ContainerRegistryTaskPlatform struct {
	// The operating system type required for the task.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#os ContainerRegistryTask#os}
	Os *string `field:"required" json:"os" yaml:"os"`
	// The OS architecture.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#architecture ContainerRegistryTask#architecture}
	Architecture *string `field:"optional" json:"architecture" yaml:"architecture"`
	// The variant of the CPU.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#variant ContainerRegistryTask#variant}
	Variant *string `field:"optional" json:"variant" yaml:"variant"`
}

