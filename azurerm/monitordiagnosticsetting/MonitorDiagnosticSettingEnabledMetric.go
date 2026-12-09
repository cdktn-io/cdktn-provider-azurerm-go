// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitordiagnosticsetting


type MonitorDiagnosticSettingEnabledMetric struct {
	// The name of a Diagnostic Metric Category for this Resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_diagnostic_setting#category MonitorDiagnosticSetting#category}
	Category *string `field:"required" json:"category" yaml:"category"`
}

