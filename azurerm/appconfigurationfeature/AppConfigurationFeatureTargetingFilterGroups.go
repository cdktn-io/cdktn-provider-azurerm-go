// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package appconfigurationfeature


type AppConfigurationFeatureTargetingFilterGroups struct {
	// The name of the group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration_feature#name AppConfigurationFeature#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Rollout percentage of the group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration_feature#rollout_percentage AppConfigurationFeature#rollout_percentage}
	RolloutPercentage *float64 `field:"required" json:"rolloutPercentage" yaml:"rolloutPercentage"`
}

