// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerappjob


type ContainerAppJobTemplateInitContainerVolumeMounts struct {
	// The name of the volume to mount.
	//
	// This must match the name of a volume defined in the `volume` block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app_job#name ContainerAppJob#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The path within the container at which the volume should be mounted. Must not contain `:`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app_job#path ContainerAppJob#path}
	Path *string `field:"required" json:"path" yaml:"path"`
	// The sub path of the volume to be mounted in the container.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app_job#sub_path ContainerAppJob#sub_path}
	SubPath *string `field:"optional" json:"subPath" yaml:"subPath"`
}

