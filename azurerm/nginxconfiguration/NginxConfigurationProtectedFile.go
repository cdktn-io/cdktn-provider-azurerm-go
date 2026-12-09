// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package nginxconfiguration


type NginxConfigurationProtectedFile struct {
	// The base-64 encoded contents of this config file.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/nginx_configuration#content NginxConfiguration#content}
	Content *string `field:"required" json:"content" yaml:"content"`
	// The path of this config file.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/nginx_configuration#virtual_path NginxConfiguration#virtual_path}
	VirtualPath *string `field:"required" json:"virtualPath" yaml:"virtualPath"`
}

