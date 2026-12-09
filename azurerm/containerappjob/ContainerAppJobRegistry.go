// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerappjob


type ContainerAppJobRegistry struct {
	// The FQDN for the Container Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app_job#server ContainerAppJob#server}
	Server *string `field:"required" json:"server" yaml:"server"`
	// The ID of the Managed Identity to use when pulling from the Container Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app_job#identity ContainerAppJob#identity}
	Identity *string `field:"optional" json:"identity" yaml:"identity"`
	// The name of the Secret Reference containing the password value for this user on the Container Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app_job#password_secret_name ContainerAppJob#password_secret_name}
	PasswordSecretName *string `field:"optional" json:"passwordSecretName" yaml:"passwordSecretName"`
	// The username to use for this Container Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app_job#username ContainerAppJob#username}
	Username *string `field:"optional" json:"username" yaml:"username"`
}

