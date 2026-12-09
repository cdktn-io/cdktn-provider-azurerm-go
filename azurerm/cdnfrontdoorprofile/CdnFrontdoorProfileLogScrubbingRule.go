// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cdnfrontdoorprofile


type CdnFrontdoorProfileLogScrubbingRule struct {
	// The variable to be scrubbed from the logs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_profile#match_variable CdnFrontdoorProfile#match_variable}
	MatchVariable *string `field:"required" json:"matchVariable" yaml:"matchVariable"`
}

