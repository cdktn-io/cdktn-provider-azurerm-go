// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package automationrunbook


type AutomationRunbookPublishContentLink struct {
	// The URI of the runbook content.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_runbook#uri AutomationRunbook#uri}
	Uri *string `field:"required" json:"uri" yaml:"uri"`
	// hash block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_runbook#hash AutomationRunbook#hash}
	Hash *AutomationRunbookPublishContentLinkHash `field:"optional" json:"hash" yaml:"hash"`
	// The version of the content.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_runbook#version AutomationRunbook#version}
	Version *string `field:"optional" json:"version" yaml:"version"`
}

