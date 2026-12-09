// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containergroup


type ContainerGroupInitContainer struct {
	// The container image name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#image ContainerGroup#image}
	Image *string `field:"required" json:"image" yaml:"image"`
	// The name of the Container.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#name ContainerGroup#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// A list of commands which should be run on the container.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#commands ContainerGroup#commands}
	Commands *[]*string `field:"optional" json:"commands" yaml:"commands"`
	// A list of environment variables to be set on the container. Specified as a map of name/value pairs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#environment_variables ContainerGroup#environment_variables}
	EnvironmentVariables *map[string]*string `field:"optional" json:"environmentVariables" yaml:"environmentVariables"`
	// A list of sensitive environment variables to be set on the container. Specified as a map of name/value pairs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#secure_environment_variables ContainerGroup#secure_environment_variables}
	SecureEnvironmentVariables *map[string]*string `field:"optional" json:"secureEnvironmentVariables" yaml:"secureEnvironmentVariables"`
	// security block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#security ContainerGroup#security}
	Security interface{} `field:"optional" json:"security" yaml:"security"`
	// volume block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#volume ContainerGroup#volume}
	Volume interface{} `field:"optional" json:"volume" yaml:"volume"`
}

