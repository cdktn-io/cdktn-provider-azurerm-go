// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package automationschedule


type AutomationScheduleMonthlyOccurrence struct {
	// Day of the occurrence.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_schedule#day AutomationSchedule#day}
	Day *string `field:"required" json:"day" yaml:"day"`
	// Occurrence of the week within the month. `-1` for last week within the month.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_schedule#occurrence AutomationSchedule#occurrence}
	Occurrence *float64 `field:"required" json:"occurrence" yaml:"occurrence"`
}

