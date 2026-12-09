// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitoractivitylogalert


type MonitorActivityLogAlertCriteriaServiceHealth struct {
	// Events this alert will monitor.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#events MonitorActivityLogAlert#events}
	Events *[]*string `field:"optional" json:"events" yaml:"events"`
	// Locations this alert will monitor. For example, `West Europe`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#locations MonitorActivityLogAlert#locations}
	Locations *[]*string `field:"optional" json:"locations" yaml:"locations"`
	// Services this alert will monitor. For example, `Activity Logs & Alerts`, `Action Groups`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#services MonitorActivityLogAlert#services}
	Services *[]*string `field:"optional" json:"services" yaml:"services"`
}

