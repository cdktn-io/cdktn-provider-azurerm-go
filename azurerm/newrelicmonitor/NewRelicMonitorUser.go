// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package newrelicmonitor


type NewRelicMonitorUser struct {
	// The user Email.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/new_relic_monitor#email NewRelicMonitor#email}
	Email *string `field:"required" json:"email" yaml:"email"`
	// The first name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/new_relic_monitor#first_name NewRelicMonitor#first_name}
	FirstName *string `field:"required" json:"firstName" yaml:"firstName"`
	// The last name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/new_relic_monitor#last_name NewRelicMonitor#last_name}
	LastName *string `field:"required" json:"lastName" yaml:"lastName"`
	// The contact phone number.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/new_relic_monitor#phone_number NewRelicMonitor#phone_number}
	PhoneNumber *string `field:"required" json:"phoneNumber" yaml:"phoneNumber"`
}

