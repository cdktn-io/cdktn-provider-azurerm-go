// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cdnfrontdoorrule


type CdnFrontdoorRuleConditionsPostArgument struct {
	// A string value representing the name of the `POST` argument.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#name CdnFrontdoorRule#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// A condition operator.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#operator CdnFrontdoorRule#operator}
	Operator *string `field:"required" json:"operator" yaml:"operator"`
	// A list of condition transforms. A maximum of `4` transforms may be defined.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#transforms CdnFrontdoorRule#transforms}
	Transforms *[]*string `field:"optional" json:"transforms" yaml:"transforms"`
	// The values to match. If multiple values are specified, they are evaluated using `OR` logic.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_rule#values CdnFrontdoorRule#values}
	Values *[]*string `field:"optional" json:"values" yaml:"values"`
}

