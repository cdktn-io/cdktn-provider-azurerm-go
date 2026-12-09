// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package automationrunbook


type AutomationRunbookPublishContentLinkHash struct {
	// The hash algorithm used to hash the content.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_runbook#algorithm AutomationRunbook#algorithm}
	Algorithm *string `field:"required" json:"algorithm" yaml:"algorithm"`
	// The expected hash value of the content.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_runbook#value AutomationRunbook#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

