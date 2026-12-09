// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitordiagnosticsetting


type MonitorDiagnosticSettingEnabledLog struct {
	// The name of a Diagnostic Log Category for this Resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_diagnostic_setting#category MonitorDiagnosticSetting#category}
	Category *string `field:"optional" json:"category" yaml:"category"`
	// The name of a Diagnostic Log Category Group for this Resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_diagnostic_setting#category_group MonitorDiagnosticSetting#category_group}
	CategoryGroup *string `field:"optional" json:"categoryGroup" yaml:"categoryGroup"`
}

