// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitoractiongroup


type MonitorActionGroupLogicAppReceiver struct {
	// The callback URL where HTTP request sent to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_action_group#callback_url MonitorActionGroup#callback_url}
	CallbackUrl *string `field:"required" json:"callbackUrl" yaml:"callbackUrl"`
	// The name of the Logic App receiver.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_action_group#name MonitorActionGroup#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The Azure resource ID of the Logic App.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_action_group#resource_id MonitorActionGroup#resource_id}
	ResourceId *string `field:"required" json:"resourceId" yaml:"resourceId"`
	// Enables or disables the common alert schema.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_action_group#use_common_alert_schema MonitorActionGroup#use_common_alert_schema}
	UseCommonAlertSchema interface{} `field:"optional" json:"useCommonAlertSchema" yaml:"useCommonAlertSchema"`
}

