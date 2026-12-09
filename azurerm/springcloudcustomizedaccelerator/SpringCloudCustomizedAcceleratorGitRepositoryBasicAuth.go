// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package springcloudcustomizedaccelerator


type SpringCloudCustomizedAcceleratorGitRepositoryBasicAuth struct {
	// The password of git repository basic auth.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_customized_accelerator#password SpringCloudCustomizedAccelerator#password}
	Password *string `field:"required" json:"password" yaml:"password"`
	// The username of git repository basic auth.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_customized_accelerator#username SpringCloudCustomizedAccelerator#username}
	Username *string `field:"required" json:"username" yaml:"username"`
}

