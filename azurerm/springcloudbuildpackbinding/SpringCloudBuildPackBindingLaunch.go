// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package springcloudbuildpackbinding


type SpringCloudBuildPackBindingLaunch struct {
	// A map of non-sensitive properties for launchProperties.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_build_pack_binding#properties SpringCloudBuildPackBinding#properties}
	Properties *map[string]*string `field:"optional" json:"properties" yaml:"properties"`
	// A map of sensitive properties for launchProperties.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_build_pack_binding#secrets SpringCloudBuildPackBinding#secrets}
	Secrets *map[string]*string `field:"optional" json:"secrets" yaml:"secrets"`
}

