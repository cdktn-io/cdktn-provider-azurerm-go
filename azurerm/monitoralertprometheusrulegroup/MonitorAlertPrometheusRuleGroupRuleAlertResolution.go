// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitoralertprometheusrulegroup


type MonitorAlertPrometheusRuleGroupRuleAlertResolution struct {
	// Whether the alert is automatically resolved.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_alert_prometheus_rule_group#auto_resolved MonitorAlertPrometheusRuleGroup#auto_resolved}
	AutoResolved interface{} `field:"optional" json:"autoResolved" yaml:"autoResolved"`
	// The alert auto-resolution interval, represented in ISO 8601 duration format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_alert_prometheus_rule_group#time_to_resolve MonitorAlertPrometheusRuleGroup#time_to_resolve}
	TimeToResolve *string `field:"optional" json:"timeToResolve" yaml:"timeToResolve"`
}

