// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package logicappactionhttp


type LogicAppActionHttpRunAfter struct {
	// The name of the precedent HTTP Action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_action_http#action_name LogicAppActionHttp#action_name}
	ActionName *string `field:"required" json:"actionName" yaml:"actionName"`
	// The expected result of the precedent HTTP Action, only after which the current HTTP Action will be triggered.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_action_http#action_result LogicAppActionHttp#action_result}
	ActionResult *string `field:"required" json:"actionResult" yaml:"actionResult"`
}

