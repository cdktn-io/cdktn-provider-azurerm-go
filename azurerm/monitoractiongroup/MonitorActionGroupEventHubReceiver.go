// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitoractiongroup


type MonitorActionGroupEventHubReceiver struct {
	// The name of the specific Event Hub queue.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_action_group#event_hub_name MonitorActionGroup#event_hub_name}
	EventHubName *string `field:"required" json:"eventHubName" yaml:"eventHubName"`
	// The namespace name of the Event Hub.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_action_group#event_hub_namespace MonitorActionGroup#event_hub_namespace}
	EventHubNamespace *string `field:"required" json:"eventHubNamespace" yaml:"eventHubNamespace"`
	// The name of the EventHub Receiver, must be unique within action group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_action_group#name MonitorActionGroup#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The ID for the subscription containing this Event Hub.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_action_group#subscription_id MonitorActionGroup#subscription_id}
	SubscriptionId *string `field:"optional" json:"subscriptionId" yaml:"subscriptionId"`
	// The Tenant ID for the subscription containing this Event Hub.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_action_group#tenant_id MonitorActionGroup#tenant_id}
	TenantId *string `field:"optional" json:"tenantId" yaml:"tenantId"`
	// Whether to use common alert schema.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_action_group#use_common_alert_schema MonitorActionGroup#use_common_alert_schema}
	UseCommonAlertSchema interface{} `field:"optional" json:"useCommonAlertSchema" yaml:"useCommonAlertSchema"`
}

