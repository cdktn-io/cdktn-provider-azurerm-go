// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package logicappstandard


type LogicAppStandardConnectionString struct {
	// The name of the Connection String.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_standard#name LogicAppStandard#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The type of the Connection String.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_standard#type LogicAppStandard#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The value for the Connection String.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_standard#value LogicAppStandard#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

