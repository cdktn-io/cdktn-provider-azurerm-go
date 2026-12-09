// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerregistrytask


type ContainerRegistryTaskRegistryCredentialCustom struct {
	// The login server of the custom Container Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#login_server ContainerRegistryTask#login_server}
	LoginServer *string `field:"required" json:"loginServer" yaml:"loginServer"`
	// The Managed Identity assigned to this custom credential.
	//
	// For User Assigned Identity, the value is the client ID of the identity. For System Assigned Identity, the value is `[system]`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#identity ContainerRegistryTask#identity}
	Identity *string `field:"optional" json:"identity" yaml:"identity"`
	// The password for logging into the custom Container Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#password ContainerRegistryTask#password}
	Password *string `field:"optional" json:"password" yaml:"password"`
	// The username for logging into the custom Container Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#username ContainerRegistryTask#username}
	Username *string `field:"optional" json:"username" yaml:"username"`
}

