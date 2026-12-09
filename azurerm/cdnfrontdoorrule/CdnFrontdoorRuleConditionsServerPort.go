// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cdnfrontdoorrule


type CdnFrontdoorRuleConditionsServerPort struct {
	// A condition operator.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#operator CdnFrontdoorRule#operator}
	Operator *string `field:"required" json:"operator" yaml:"operator"`
	// A list of one or more values representing the server port to match.
	//
	// If multiple values are specified, they are evaluated using `OR` logic.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#values CdnFrontdoorRule#values}
	Values *[]*string `field:"optional" json:"values" yaml:"values"`
}

