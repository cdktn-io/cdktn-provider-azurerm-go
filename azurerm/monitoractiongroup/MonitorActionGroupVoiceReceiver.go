// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitoractiongroup


type MonitorActionGroupVoiceReceiver struct {
	// The country code of the voice receiver.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_action_group#country_code MonitorActionGroup#country_code}
	CountryCode *string `field:"required" json:"countryCode" yaml:"countryCode"`
	// The name of the voice receiver.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_action_group#name MonitorActionGroup#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The phone number of the voice receiver.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_action_group#phone_number MonitorActionGroup#phone_number}
	PhoneNumber *string `field:"required" json:"phoneNumber" yaml:"phoneNumber"`
}

