// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitoractiongroup


type MonitorActionGroupWebhookReceiverAadAuth struct {
	// The webhook application object ID for AAD auth.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_action_group#object_id MonitorActionGroup#object_id}
	ObjectId *string `field:"required" json:"objectId" yaml:"objectId"`
	// The identifier URI for AAD auth.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_action_group#identifier_uri MonitorActionGroup#identifier_uri}
	IdentifierUri *string `field:"optional" json:"identifierUri" yaml:"identifierUri"`
	// The tenant ID for AAD auth.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_action_group#tenant_id MonitorActionGroup#tenant_id}
	TenantId *string `field:"optional" json:"tenantId" yaml:"tenantId"`
}

