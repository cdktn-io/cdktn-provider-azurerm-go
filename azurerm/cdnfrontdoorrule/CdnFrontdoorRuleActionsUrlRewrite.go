// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cdnfrontdoorrule


type CdnFrontdoorRuleActionsUrlRewrite struct {
	// The destination path to use in the rewrite.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#destination_path CdnFrontdoorRule#destination_path}
	DestinationPath *string `field:"required" json:"destinationPath" yaml:"destinationPath"`
	// The source pattern in the URL path to replace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#source_pattern CdnFrontdoorRule#source_pattern}
	SourcePattern *string `field:"required" json:"sourcePattern" yaml:"sourcePattern"`
	// Whether to append the remaining path after the source pattern to the new destination path.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#preserve_unmatched_path_enabled CdnFrontdoorRule#preserve_unmatched_path_enabled}
	PreserveUnmatchedPathEnabled interface{} `field:"optional" json:"preserveUnmatchedPathEnabled" yaml:"preserveUnmatchedPathEnabled"`
}

