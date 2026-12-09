// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package automationpowershell72module


type AutomationPowershell72ModuleModuleLinkHash struct {
	// The algorithm used for the hash content.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_powershell72_module#algorithm AutomationPowershell72Module#algorithm}
	Algorithm *string `field:"required" json:"algorithm" yaml:"algorithm"`
	// The hash value of the content.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_powershell72_module#value AutomationPowershell72Module#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

