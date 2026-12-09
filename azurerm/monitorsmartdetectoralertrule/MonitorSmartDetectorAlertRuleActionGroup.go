// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitorsmartdetectoralertrule


type MonitorSmartDetectorAlertRuleActionGroup struct {
	// The action group IDs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_smart_detector_alert_rule#ids MonitorSmartDetectorAlertRule#ids}
	Ids *[]*string `field:"required" json:"ids" yaml:"ids"`
	// A custom email subject if Email Receiver is specified in Monitor Action Group resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_smart_detector_alert_rule#email_subject MonitorSmartDetectorAlertRule#email_subject}
	EmailSubject *string `field:"optional" json:"emailSubject" yaml:"emailSubject"`
	// A JSON String which Specifies the custom webhook payload if Webhook Receiver is specified in Monitor Action Group resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_smart_detector_alert_rule#webhook_payload MonitorSmartDetectorAlertRule#webhook_payload}
	WebhookPayload *string `field:"optional" json:"webhookPayload" yaml:"webhookPayload"`
}

