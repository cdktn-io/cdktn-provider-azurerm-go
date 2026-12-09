// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadogmonitor


type DatadogMonitorUser struct {
	// Email of the user used by Datadog for contacting them if needed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/datadog_monitor#email DatadogMonitor#email}
	Email *string `field:"required" json:"email" yaml:"email"`
	// The name which should be used for this user_info.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/datadog_monitor#name DatadogMonitor#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Phone number of the user used by Datadog for contacting them if needed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/datadog_monitor#phone_number DatadogMonitor#phone_number}
	PhoneNumber *string `field:"optional" json:"phoneNumber" yaml:"phoneNumber"`
}

