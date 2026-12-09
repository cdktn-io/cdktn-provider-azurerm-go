// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerconnectedregistry


type ContainerConnectedRegistryNotification struct {
	// The action of the artifact that wants to be subscribed for the Connected Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_connected_registry#action ContainerConnectedRegistry#action}
	Action *string `field:"required" json:"action" yaml:"action"`
	// The name of the artifact that wants to be subscribed for the Connected Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_connected_registry#name ContainerConnectedRegistry#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The digest of the artifact that wants to be subscribed for the Connected Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_connected_registry#digest ContainerConnectedRegistry#digest}
	Digest *string `field:"optional" json:"digest" yaml:"digest"`
	// The tag of the artifact that wants to be subscribed for the Connected Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_connected_registry#tag ContainerConnectedRegistry#tag}
	Tag *string `field:"optional" json:"tag" yaml:"tag"`
}

