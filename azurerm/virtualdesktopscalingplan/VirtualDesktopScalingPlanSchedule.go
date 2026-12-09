// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualdesktopscalingplan


type VirtualDesktopScalingPlanSchedule struct {
	// A list of days of the week on which this schedule will be used.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_scaling_plan#days_of_week VirtualDesktopScalingPlan#days_of_week}
	DaysOfWeek *[]*string `field:"required" json:"daysOfWeek" yaml:"daysOfWeek"`
	// The name of the schedule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_scaling_plan#name VirtualDesktopScalingPlan#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The load balancing algorithm to use during Off-Peak Hours.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_scaling_plan#off_peak_load_balancing_algorithm VirtualDesktopScalingPlan#off_peak_load_balancing_algorithm}
	OffPeakLoadBalancingAlgorithm *string `field:"required" json:"offPeakLoadBalancingAlgorithm" yaml:"offPeakLoadBalancingAlgorithm"`
	// The time at which Off-Peak scaling will begin.
	//
	// This is also the end-time for the Ramp-Down period. The time must be specified in `HH:MM` format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_scaling_plan#off_peak_start_time VirtualDesktopScalingPlan#off_peak_start_time}
	OffPeakStartTime *string `field:"required" json:"offPeakStartTime" yaml:"offPeakStartTime"`
	// The load balancing algorithm to use during Peak Hours.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_scaling_plan#peak_load_balancing_algorithm VirtualDesktopScalingPlan#peak_load_balancing_algorithm}
	PeakLoadBalancingAlgorithm *string `field:"required" json:"peakLoadBalancingAlgorithm" yaml:"peakLoadBalancingAlgorithm"`
	// The time at which Peak scaling will begin.
	//
	// This is also the end-time for the Ramp-Up period. The time must be specified in `HH:MM` format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_scaling_plan#peak_start_time VirtualDesktopScalingPlan#peak_start_time}
	PeakStartTime *string `field:"required" json:"peakStartTime" yaml:"peakStartTime"`
	// This is the value in percentage of used host pool capacity that will be considered to evaluate whether to turn on/off Virtual Machines during the ramp-down and off-peak hours.
	//
	// For example, if capacity threshold is specified as 60% and your total host pool capacity is 100 sessions, autoscale will turn on additional session hosts once the host pool exceeds a load of 60 sessions.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_scaling_plan#ramp_down_capacity_threshold_percent VirtualDesktopScalingPlan#ramp_down_capacity_threshold_percent}
	RampDownCapacityThresholdPercent *float64 `field:"required" json:"rampDownCapacityThresholdPercent" yaml:"rampDownCapacityThresholdPercent"`
	// Whether users will be forced to log-off session hosts once the `ramp_down_wait_time_minutes` value has been exceeded during the Ramp-Down period.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_scaling_plan#ramp_down_force_logoff_users VirtualDesktopScalingPlan#ramp_down_force_logoff_users}
	RampDownForceLogoffUsers interface{} `field:"required" json:"rampDownForceLogoffUsers" yaml:"rampDownForceLogoffUsers"`
	// The load balancing algorithm to use during the Ramp-Down period.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_scaling_plan#ramp_down_load_balancing_algorithm VirtualDesktopScalingPlan#ramp_down_load_balancing_algorithm}
	RampDownLoadBalancingAlgorithm *string `field:"required" json:"rampDownLoadBalancingAlgorithm" yaml:"rampDownLoadBalancingAlgorithm"`
	// The minimum percentage of session host Virtual Machines that you would like to get to for ramp-down and off-peak hours.
	//
	// For example, if Minimum percentage of hosts is specified as 10% and total number of session hosts in your host pool is 10, autoscale will ensure a minimum of 1 session host is available to take user connections.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_scaling_plan#ramp_down_minimum_hosts_percent VirtualDesktopScalingPlan#ramp_down_minimum_hosts_percent}
	RampDownMinimumHostsPercent *float64 `field:"required" json:"rampDownMinimumHostsPercent" yaml:"rampDownMinimumHostsPercent"`
	// The notification message to send to users during Ramp-Down period when they are required to log-off.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_scaling_plan#ramp_down_notification_message VirtualDesktopScalingPlan#ramp_down_notification_message}
	RampDownNotificationMessage *string `field:"required" json:"rampDownNotificationMessage" yaml:"rampDownNotificationMessage"`
	// The time at which Ramp-Down scaling will begin.
	//
	// This is also the end-time for the Ramp-Up period. The time must be specified in `HH:MM` format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_scaling_plan#ramp_down_start_time VirtualDesktopScalingPlan#ramp_down_start_time}
	RampDownStartTime *string `field:"required" json:"rampDownStartTime" yaml:"rampDownStartTime"`
	// Controls Session Host shutdown behaviour during Ramp-Down period.
	//
	// Session Hosts can either be shutdown when all sessions on the Session Host have ended, or when there are no Active sessions left on the Session Host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_scaling_plan#ramp_down_stop_hosts_when VirtualDesktopScalingPlan#ramp_down_stop_hosts_when}
	RampDownStopHostsWhen *string `field:"required" json:"rampDownStopHostsWhen" yaml:"rampDownStopHostsWhen"`
	// The number of minutes during Ramp-Down period that autoscale will wait after setting the session host VMs to drain mode, notifying any currently signed in users to save their work before forcing the users to logoff.
	//
	// Once all user sessions on the session host VM have been logged off, Autoscale will shut down the VM.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_scaling_plan#ramp_down_wait_time_minutes VirtualDesktopScalingPlan#ramp_down_wait_time_minutes}
	RampDownWaitTimeMinutes *float64 `field:"required" json:"rampDownWaitTimeMinutes" yaml:"rampDownWaitTimeMinutes"`
	// The load balancing algorithm to use during the Ramp-Up period.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_scaling_plan#ramp_up_load_balancing_algorithm VirtualDesktopScalingPlan#ramp_up_load_balancing_algorithm}
	RampUpLoadBalancingAlgorithm *string `field:"required" json:"rampUpLoadBalancingAlgorithm" yaml:"rampUpLoadBalancingAlgorithm"`
	// The time at which Ramp-Up scaling will begin.
	//
	// This is also the end-time for the Ramp-Up period. The time must be specified in `HH:MM` format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_scaling_plan#ramp_up_start_time VirtualDesktopScalingPlan#ramp_up_start_time}
	RampUpStartTime *string `field:"required" json:"rampUpStartTime" yaml:"rampUpStartTime"`
	// This is the value of percentage of used host pool capacity that will be considered to evaluate whether to turn on/off Virtual Machines during the ramp-up and peak hours.
	//
	// For example, if capacity threshold is specified as `60%` and your total host pool capacity is `100` sessions, autoscale will turn on additional session hosts once the host pool exceeds a load of `60` sessions.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_scaling_plan#ramp_up_capacity_threshold_percent VirtualDesktopScalingPlan#ramp_up_capacity_threshold_percent}
	RampUpCapacityThresholdPercent *float64 `field:"optional" json:"rampUpCapacityThresholdPercent" yaml:"rampUpCapacityThresholdPercent"`
	// The minimum percentage of session host Virtual Machines to start during ramp-up for peak hours.
	//
	// For example, if Minimum percentage of hosts is specified as `10%` and total number of session hosts in your host pool is `10`, autoscale will ensure a minimum of `1` session host is available to take user connections.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_scaling_plan#ramp_up_minimum_hosts_percent VirtualDesktopScalingPlan#ramp_up_minimum_hosts_percent}
	RampUpMinimumHostsPercent *float64 `field:"optional" json:"rampUpMinimumHostsPercent" yaml:"rampUpMinimumHostsPercent"`
}

