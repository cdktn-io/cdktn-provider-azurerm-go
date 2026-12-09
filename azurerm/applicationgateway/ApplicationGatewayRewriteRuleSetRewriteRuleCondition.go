// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationgateway


type ApplicationGatewayRewriteRuleSetRewriteRuleCondition struct {
	// The pattern, either fixed string or regular expression, that evaluates the truthfulness of the condition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#pattern ApplicationGateway#pattern}
	Pattern *string `field:"required" json:"pattern" yaml:"pattern"`
	// The [variable](https://learn.microsoft.com/azure/application-gateway/rewrite-http-headers#server-variables) of the condition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#variable ApplicationGateway#variable}
	Variable *string `field:"required" json:"variable" yaml:"variable"`
	// Perform a case in-sensitive comparison.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#ignore_case ApplicationGateway#ignore_case}
	IgnoreCase interface{} `field:"optional" json:"ignoreCase" yaml:"ignoreCase"`
	// Negate the result of the condition evaluation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#negate ApplicationGateway#negate}
	Negate interface{} `field:"optional" json:"negate" yaml:"negate"`
}

