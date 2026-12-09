// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package appconfigurationfeature


type AppConfigurationFeatureTargetingFilter struct {
	// A number representing the percentage of the entire user base.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration_feature#default_rollout_percentage AppConfigurationFeature#default_rollout_percentage}
	DefaultRolloutPercentage *float64 `field:"required" json:"defaultRolloutPercentage" yaml:"defaultRolloutPercentage"`
	// groups block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration_feature#groups AppConfigurationFeature#groups}
	Groups interface{} `field:"optional" json:"groups" yaml:"groups"`
	// A list of users to target for this feature.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration_feature#users AppConfigurationFeature#users}
	Users *[]*string `field:"optional" json:"users" yaml:"users"`
}

