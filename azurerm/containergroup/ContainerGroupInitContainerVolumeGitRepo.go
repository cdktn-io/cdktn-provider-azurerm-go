// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containergroup


type ContainerGroupInitContainerVolumeGitRepo struct {
	// The Git repository to be cloned.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#url ContainerGroup#url}
	Url *string `field:"required" json:"url" yaml:"url"`
	// The directory into which the repository should be cloned.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#directory ContainerGroup#directory}
	Directory *string `field:"optional" json:"directory" yaml:"directory"`
	// The commit hash of the revision to be cloned. If unspecified, the HEAD revision is cloned.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#revision ContainerGroup#revision}
	Revision *string `field:"optional" json:"revision" yaml:"revision"`
}

