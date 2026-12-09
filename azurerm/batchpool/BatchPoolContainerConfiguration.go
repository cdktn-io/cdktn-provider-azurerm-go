// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package batchpool


type BatchPoolContainerConfiguration struct {
	// A list of container image names to use, as would be specified by `docker pull`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#container_image_names BatchPool#container_image_names}
	ContainerImageNames *[]*string `field:"optional" json:"containerImageNames" yaml:"containerImageNames"`
	// Additional container registries from which container images can be pulled by the pool's VMs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#container_registries BatchPool#container_registries}
	ContainerRegistries interface{} `field:"optional" json:"containerRegistries" yaml:"containerRegistries"`
	// The type of container configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#type BatchPool#type}
	Type *string `field:"optional" json:"type" yaml:"type"`
}

