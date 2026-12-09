// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containergroup


type ContainerGroupContainerReadinessProbeHttpGet struct {
	// A map of HTTP headers used to access on the container.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#http_headers ContainerGroup#http_headers}
	HttpHeaders *map[string]*string `field:"optional" json:"httpHeaders" yaml:"httpHeaders"`
	// Path to access on the HTTP server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#path ContainerGroup#path}
	Path *string `field:"optional" json:"path" yaml:"path"`
	// Number of the port to access on the container.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#port ContainerGroup#port}
	Port *float64 `field:"optional" json:"port" yaml:"port"`
	// Scheme to use for connecting to the host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#scheme ContainerGroup#scheme}
	Scheme *string `field:"optional" json:"scheme" yaml:"scheme"`
}

