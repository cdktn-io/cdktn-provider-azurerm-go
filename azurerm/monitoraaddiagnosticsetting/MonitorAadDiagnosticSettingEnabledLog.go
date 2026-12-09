// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitoraaddiagnosticsetting


type MonitorAadDiagnosticSettingEnabledLog struct {
	// The log category for the Azure Active Directory Diagnostic.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_aad_diagnostic_setting#category MonitorAadDiagnosticSetting#category}
	Category *string `field:"required" json:"category" yaml:"category"`
}

