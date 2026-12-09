// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package logicappworkflow


type LogicAppWorkflowAccessControlTrigger struct {
	// A list of the allowed caller IP address ranges.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#allowed_caller_ip_address_range LogicAppWorkflow#allowed_caller_ip_address_range}
	AllowedCallerIpAddressRange *[]*string `field:"optional" json:"allowedCallerIpAddressRange" yaml:"allowedCallerIpAddressRange"`
	// open_authentication_policy block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#open_authentication_policy LogicAppWorkflow#open_authentication_policy}
	OpenAuthenticationPolicy interface{} `field:"optional" json:"openAuthenticationPolicy" yaml:"openAuthenticationPolicy"`
}

