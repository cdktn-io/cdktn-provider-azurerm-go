// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitorautoscalesetting


type MonitorAutoscaleSettingProfileFixedDate struct {
	// The end date for the profile, formatted as an RFC3339 date string.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#end MonitorAutoscaleSetting#end}
	End *string `field:"required" json:"end" yaml:"end"`
	// The start date for the profile, formatted as an RFC3339 date string.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#start MonitorAutoscaleSetting#start}
	Start *string `field:"required" json:"start" yaml:"start"`
	// The Time Zone of the `start` and `end` times. A list of [possible values can be found here](https://learn.microsoft.com/rest/api/monitor/autoscale-settings/create-or-update?view=rest-monitor-2022-10-01&tabs=HTTP#recurrentschedule).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#timezone MonitorAutoscaleSetting#timezone}
	Timezone *string `field:"optional" json:"timezone" yaml:"timezone"`
}

