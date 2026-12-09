// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitorscheduledqueryrulesalert


type MonitorScheduledQueryRulesAlertAction struct {
	// List of action group reference resource IDs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_scheduled_query_rules_alert#action_group MonitorScheduledQueryRulesAlert#action_group}
	ActionGroup *[]*string `field:"required" json:"actionGroup" yaml:"actionGroup"`
	// Custom payload to be sent for all webhook payloads in alerting action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_scheduled_query_rules_alert#custom_webhook_payload MonitorScheduledQueryRulesAlert#custom_webhook_payload}
	CustomWebhookPayload *string `field:"optional" json:"customWebhookPayload" yaml:"customWebhookPayload"`
	// Custom subject override for all email IDs in Azure action group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_scheduled_query_rules_alert#email_subject MonitorScheduledQueryRulesAlert#email_subject}
	EmailSubject *string `field:"optional" json:"emailSubject" yaml:"emailSubject"`
}

