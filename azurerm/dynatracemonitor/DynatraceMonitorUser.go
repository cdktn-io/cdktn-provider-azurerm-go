// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dynatracemonitor


type DynatraceMonitorUser struct {
	// Email of the user used by Dynatrace for contacting them if needed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dynatrace_monitor#email DynatraceMonitor#email}
	Email *string `field:"required" json:"email" yaml:"email"`
	// First name of the user.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dynatrace_monitor#first_name DynatraceMonitor#first_name}
	FirstName *string `field:"required" json:"firstName" yaml:"firstName"`
	// Last name of the user.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dynatrace_monitor#last_name DynatraceMonitor#last_name}
	LastName *string `field:"required" json:"lastName" yaml:"lastName"`
	// Country of the user.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dynatrace_monitor#country DynatraceMonitor#country}
	Country *string `field:"optional" json:"country" yaml:"country"`
	// Phone number of the user by Dynatrace for contacting them if needed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dynatrace_monitor#phone_number DynatraceMonitor#phone_number}
	PhoneNumber *string `field:"optional" json:"phoneNumber" yaml:"phoneNumber"`
}

