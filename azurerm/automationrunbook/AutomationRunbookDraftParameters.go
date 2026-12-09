// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package automationrunbook


type AutomationRunbookDraftParameters struct {
	// The name of the parameter.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_runbook#key AutomationRunbook#key}
	Key *string `field:"required" json:"key" yaml:"key"`
	// The type of this parameter.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_runbook#type AutomationRunbook#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The default value of the parameter.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_runbook#default_value AutomationRunbook#default_value}
	DefaultValue *string `field:"optional" json:"defaultValue" yaml:"defaultValue"`
	// Whether this parameter is mandatory.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_runbook#mandatory AutomationRunbook#mandatory}
	Mandatory interface{} `field:"optional" json:"mandatory" yaml:"mandatory"`
	// The position of the parameter.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_runbook#position AutomationRunbook#position}
	Position *float64 `field:"optional" json:"position" yaml:"position"`
}

