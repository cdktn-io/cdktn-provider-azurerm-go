// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package logicapptriggerrecurrence


type LogicAppTriggerRecurrenceSchedule struct {
	// A list of hours when the trigger should run.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_trigger_recurrence#at_these_hours LogicAppTriggerRecurrence#at_these_hours}
	AtTheseHours *[]*float64 `field:"optional" json:"atTheseHours" yaml:"atTheseHours"`
	// A list of minutes when the trigger should run.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_trigger_recurrence#at_these_minutes LogicAppTriggerRecurrence#at_these_minutes}
	AtTheseMinutes *[]*float64 `field:"optional" json:"atTheseMinutes" yaml:"atTheseMinutes"`
	// A list of days when the trigger should run.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_trigger_recurrence#on_these_days LogicAppTriggerRecurrence#on_these_days}
	OnTheseDays *[]*string `field:"optional" json:"onTheseDays" yaml:"onTheseDays"`
}

