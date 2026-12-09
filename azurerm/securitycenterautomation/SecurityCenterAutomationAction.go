// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package securitycenterautomation


type SecurityCenterAutomationAction struct {
	// The resource ID of the target Logic App, Event Hub namespace or Log Analytics Workspace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_automation#resource_id SecurityCenterAutomation#resource_id}
	ResourceId *string `field:"required" json:"resourceId" yaml:"resourceId"`
	// Type of Azure resource to send data to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_automation#type SecurityCenterAutomation#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// A connection string to send data to the target Event Hub namespace, this should include a key with send permissions.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_automation#connection_string SecurityCenterAutomation#connection_string}
	ConnectionString *string `field:"optional" json:"connectionString" yaml:"connectionString"`
	// The callback URL to trigger the Logic App that will receive and process data sent by this automation.
	//
	// This can be found in the Azure Portal under "See trigger history".
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_automation#trigger_url SecurityCenterAutomation#trigger_url}
	TriggerUrl *string `field:"optional" json:"triggerUrl" yaml:"triggerUrl"`
}

