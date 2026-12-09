// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationgateway


type ApplicationGatewayWafConfigurationExclusion struct {
	// Match variable of the exclusion rule to exclude header, cookie or GET arguments.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#match_variable ApplicationGateway#match_variable}
	MatchVariable *string `field:"required" json:"matchVariable" yaml:"matchVariable"`
	// String value which will be used for the filter operation. If empty will exclude all traffic on this `match_variable`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#selector ApplicationGateway#selector}
	Selector *string `field:"optional" json:"selector" yaml:"selector"`
	// Operator which will be used to search in the variable content.
	//
	// If empty will exclude all traffic on this `match_variable`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#selector_match_operator ApplicationGateway#selector_match_operator}
	SelectorMatchOperator *string `field:"optional" json:"selectorMatchOperator" yaml:"selectorMatchOperator"`
}

