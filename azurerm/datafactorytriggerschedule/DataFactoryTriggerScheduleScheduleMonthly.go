// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datafactorytriggerschedule


type DataFactoryTriggerScheduleScheduleMonthly struct {
	// The day of the week on which the trigger runs.
	//
	// For example, a `monthly` property with a `weekday` value of `Sunday` means every Sunday of the month.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_trigger_schedule#weekday DataFactoryTriggerSchedule#weekday}
	Weekday *string `field:"required" json:"weekday" yaml:"weekday"`
	// The occurrence of the specified day during the month.
	//
	// For example, a `monthly` property with `weekday` and `week` values of `Sunday, -1` means the last Sunday of the month.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_trigger_schedule#week DataFactoryTriggerSchedule#week}
	Week *float64 `field:"optional" json:"week" yaml:"week"`
}

