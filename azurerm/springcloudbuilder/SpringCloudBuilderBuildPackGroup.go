// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package springcloudbuilder


type SpringCloudBuilderBuildPackGroup struct {
	// The name which should be used for this build pack group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_builder#name SpringCloudBuilder#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// A list of the build pack's IDs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_builder#build_pack_ids SpringCloudBuilder#build_pack_ids}
	BuildPackIds *[]*string `field:"optional" json:"buildPackIds" yaml:"buildPackIds"`
}

