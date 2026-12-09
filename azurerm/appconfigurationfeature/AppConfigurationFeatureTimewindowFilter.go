// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package appconfigurationfeature


type AppConfigurationFeatureTimewindowFilter struct {
	// The latest timestamp the feature is enabled. The timestamp must be in RFC3339 format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration_feature#end AppConfigurationFeature#end}
	End *string `field:"optional" json:"end" yaml:"end"`
	// The earliest timestamp the feature is enabled. The timestamp must be in RFC3339 format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration_feature#start AppConfigurationFeature#start}
	Start *string `field:"optional" json:"start" yaml:"start"`
}

