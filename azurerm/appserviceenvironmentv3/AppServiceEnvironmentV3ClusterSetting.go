// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package appserviceenvironmentv3


type AppServiceEnvironmentV3ClusterSetting struct {
	// The name of the Cluster Setting.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_service_environment_v3#name AppServiceEnvironmentV3#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The value for the Cluster Setting.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_service_environment_v3#value AppServiceEnvironmentV3#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

