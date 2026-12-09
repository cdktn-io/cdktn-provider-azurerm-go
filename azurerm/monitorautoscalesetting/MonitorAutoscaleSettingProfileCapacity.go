// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitorautoscalesetting


type MonitorAutoscaleSettingProfileCapacity struct {
	// The number of instances that are available for scaling if metrics are not available for evaluation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#default MonitorAutoscaleSetting#default}
	Default *float64 `field:"required" json:"default" yaml:"default"`
	// The maximum number of instances for this resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#maximum MonitorAutoscaleSetting#maximum}
	Maximum *float64 `field:"required" json:"maximum" yaml:"maximum"`
	// The minimum number of instances for this resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#minimum MonitorAutoscaleSetting#minimum}
	Minimum *float64 `field:"required" json:"minimum" yaml:"minimum"`
}

