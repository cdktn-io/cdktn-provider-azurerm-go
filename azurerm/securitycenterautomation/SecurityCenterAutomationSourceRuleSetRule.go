// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package securitycenterautomation


type SecurityCenterAutomationSourceRuleSetRule struct {
	// A value that will be compared with the value in `property_path`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_automation#expected_value SecurityCenterAutomation#expected_value}
	ExpectedValue *string `field:"required" json:"expectedValue" yaml:"expectedValue"`
	// The comparison operator to use, must be one of: `Contains`, `EndsWith`, `Equals`, `GreaterThan`, `GreaterThanOrEqualTo`, `LesserThan`, `LesserThanOrEqualTo`, `NotEquals`, `StartsWith`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_automation#operator SecurityCenterAutomation#operator}
	Operator *string `field:"required" json:"operator" yaml:"operator"`
	// The JPath of the entity model property that should be checked.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_automation#property_path SecurityCenterAutomation#property_path}
	PropertyPath *string `field:"required" json:"propertyPath" yaml:"propertyPath"`
	// The data type of the compared operands, must be one of: `Integer`, `String`, `Boolean` or `Number`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_automation#property_type SecurityCenterAutomation#property_type}
	PropertyType *string `field:"required" json:"propertyType" yaml:"propertyType"`
}

