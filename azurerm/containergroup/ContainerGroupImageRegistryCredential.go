// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containergroup


type ContainerGroupImageRegistryCredential struct {
	// The address to use to connect to the registry without protocol (`https`/`http`). For example: `myacr.acr.io`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#server ContainerGroup#server}
	Server *string `field:"required" json:"server" yaml:"server"`
	// The password with which to connect to the registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#password ContainerGroup#password}
	Password *string `field:"optional" json:"password" yaml:"password"`
	// The identity ID for the private registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#user_assigned_identity_id ContainerGroup#user_assigned_identity_id}
	UserAssignedIdentityId *string `field:"optional" json:"userAssignedIdentityId" yaml:"userAssignedIdentityId"`
	// The username with which to connect to the registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#username ContainerGroup#username}
	Username *string `field:"optional" json:"username" yaml:"username"`
}

