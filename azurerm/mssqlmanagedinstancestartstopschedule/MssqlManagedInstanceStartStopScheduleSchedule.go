// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqlmanagedinstancestartstopschedule


type MssqlManagedInstanceStartStopScheduleSchedule struct {
	// Start day of the schedule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance_start_stop_schedule#start_day MssqlManagedInstanceStartStopSchedule#start_day}
	StartDay *string `field:"required" json:"startDay" yaml:"startDay"`
	// Start time of the schedule in 24-hour format (e.g., `08:00`).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance_start_stop_schedule#start_time MssqlManagedInstanceStartStopSchedule#start_time}
	StartTime *string `field:"required" json:"startTime" yaml:"startTime"`
	// Stop day of the schedule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance_start_stop_schedule#stop_day MssqlManagedInstanceStartStopSchedule#stop_day}
	StopDay *string `field:"required" json:"stopDay" yaml:"stopDay"`
	// Stop time of the schedule in 24-hour format (e.g., `17:00`).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance_start_stop_schedule#stop_time MssqlManagedInstanceStartStopSchedule#stop_time}
	StopTime *string `field:"required" json:"stopTime" yaml:"stopTime"`
}

