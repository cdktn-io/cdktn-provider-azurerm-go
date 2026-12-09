// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerregistrytask


type ContainerRegistryTaskRegistryCredentialSource struct {
	// The login mode for the source registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#login_mode ContainerRegistryTask#login_mode}
	LoginMode *string `field:"required" json:"loginMode" yaml:"loginMode"`
}

