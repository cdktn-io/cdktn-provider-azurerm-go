// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitoractivitylogalert


type MonitorActivityLogAlertCriteriaResourceHealth struct {
	// The current resource health statuses that will log an alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#current MonitorActivityLogAlert#current}
	Current *[]*string `field:"optional" json:"current" yaml:"current"`
	// The previous resource health statuses that will log an alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#previous MonitorActivityLogAlert#previous}
	Previous *[]*string `field:"optional" json:"previous" yaml:"previous"`
	// The reason that will log an alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#reason MonitorActivityLogAlert#reason}
	Reason *[]*string `field:"optional" json:"reason" yaml:"reason"`
}

