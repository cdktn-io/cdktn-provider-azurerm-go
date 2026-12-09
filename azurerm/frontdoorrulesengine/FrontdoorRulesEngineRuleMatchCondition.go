// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package frontdoorrulesengine


type FrontdoorRulesEngineRuleMatchCondition struct {
	// The condition operator.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_rules_engine#operator FrontdoorRulesEngine#operator}
	Operator *string `field:"required" json:"operator" yaml:"operator"`
	// Whether to negate the condition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_rules_engine#negate_condition FrontdoorRulesEngine#negate_condition}
	NegateCondition interface{} `field:"optional" json:"negateCondition" yaml:"negateCondition"`
	// Match against a specific key when `variable` is set to `PostArgs` or `RequestHeader`.
	//
	// It cannot be used with `QueryString` and `RequestMethod`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_rules_engine#selector FrontdoorRulesEngine#selector}
	Selector *string `field:"optional" json:"selector" yaml:"selector"`
	// The condition transform.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_rules_engine#transform FrontdoorRulesEngine#transform}
	Transform *[]*string `field:"optional" json:"transform" yaml:"transform"`
	// A list of values.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_rules_engine#value FrontdoorRulesEngine#value}
	Value *[]*string `field:"optional" json:"value" yaml:"value"`
	// The condition variable.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_rules_engine#variable FrontdoorRulesEngine#variable}
	Variable *string `field:"optional" json:"variable" yaml:"variable"`
}

