// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package logicappworkflow


type LogicAppWorkflowAccessControlTriggerOpenAuthenticationPolicyClaim struct {
	// The name of the OAuth policy claim for the Logic App Workflow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#name LogicAppWorkflow#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The value of the OAuth policy claim for the Logic App Workflow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#value LogicAppWorkflow#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

