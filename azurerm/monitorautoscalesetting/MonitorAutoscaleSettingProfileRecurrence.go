// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitorautoscalesetting


type MonitorAutoscaleSettingProfileRecurrence struct {
	// A list of days that this profile takes effect on.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#days MonitorAutoscaleSetting#days}
	Days *[]*string `field:"required" json:"days" yaml:"days"`
	// A list containing a single item, which specifies the Hour interval at which this recurrence should be triggered (in 24-hour time).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#hours MonitorAutoscaleSetting#hours}
	Hours *[]*float64 `field:"required" json:"hours" yaml:"hours"`
	// A list containing a single item which specifies the Minute interval at which this recurrence should be triggered.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#minutes MonitorAutoscaleSetting#minutes}
	Minutes *[]*float64 `field:"required" json:"minutes" yaml:"minutes"`
	// The Time Zone used for the `hours` field. A list of [possible values can be found here](https://learn.microsoft.com/rest/api/monitor/autoscale-settings/create-or-update?view=rest-monitor-2022-10-01&tabs=HTTP#recurrentschedule).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#timezone MonitorAutoscaleSetting#timezone}
	Timezone *string `field:"optional" json:"timezone" yaml:"timezone"`
}

