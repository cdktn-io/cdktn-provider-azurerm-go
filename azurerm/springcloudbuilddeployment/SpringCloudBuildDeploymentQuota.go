// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package springcloudbuilddeployment


type SpringCloudBuildDeploymentQuota struct {
	// The required CPU of the Spring Cloud Deployment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_build_deployment#cpu SpringCloudBuildDeployment#cpu}
	Cpu *string `field:"optional" json:"cpu" yaml:"cpu"`
	// The required memory size of the Spring Cloud Deployment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_build_deployment#memory SpringCloudBuildDeployment#memory}
	Memory *string `field:"optional" json:"memory" yaml:"memory"`
}

