// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package logicappworkflow


type LogicAppWorkflowAccessControlTriggerOpenAuthenticationPolicy struct {
	// claim block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#claim LogicAppWorkflow#claim}
	Claim interface{} `field:"required" json:"claim" yaml:"claim"`
	// The OAuth policy name for the Logic App Workflow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#name LogicAppWorkflow#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

