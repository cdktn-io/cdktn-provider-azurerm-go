// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitorautoscalesetting


type MonitorAutoscaleSettingProfileRuleScaleAction struct {
	// The amount of time to wait since the last scaling action before this action occurs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#cooldown MonitorAutoscaleSetting#cooldown}
	Cooldown *string `field:"required" json:"cooldown" yaml:"cooldown"`
	// The scale direction.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#direction MonitorAutoscaleSetting#direction}
	Direction *string `field:"required" json:"direction" yaml:"direction"`
	// The type of action that should occur.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#type MonitorAutoscaleSetting#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The number of instances involved in the scaling action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#value MonitorAutoscaleSetting#value}
	Value *float64 `field:"required" json:"value" yaml:"value"`
}

