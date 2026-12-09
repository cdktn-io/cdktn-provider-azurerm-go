// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dynatracemonitor


type DynatraceMonitorEnvironmentPropertiesEnvironmentInfo struct {
	// The ID of the Dynatrace environment to be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dynatrace_monitor#environment_id DynatraceMonitor#environment_id}
	EnvironmentId *string `field:"required" json:"environmentId" yaml:"environmentId"`
}

