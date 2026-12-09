// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package automationmodule


type AutomationModuleModuleLink struct {
	// The URI of the module content (zip or nupkg).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_module#uri AutomationModule#uri}
	Uri *string `field:"required" json:"uri" yaml:"uri"`
	// hash block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_module#hash AutomationModule#hash}
	Hash *AutomationModuleModuleLinkHash `field:"optional" json:"hash" yaml:"hash"`
}

