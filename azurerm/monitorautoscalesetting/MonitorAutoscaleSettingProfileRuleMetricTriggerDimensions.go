// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitorautoscalesetting


type MonitorAutoscaleSettingProfileRuleMetricTriggerDimensions struct {
	// The name of the dimension.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#name MonitorAutoscaleSetting#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The dimension operator.
	//
	// `Equals` means being equal to any of the values. `NotEquals` means being not equal to any of the values.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#operator MonitorAutoscaleSetting#operator}
	Operator *string `field:"required" json:"operator" yaml:"operator"`
	// A list of dimension values.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#values MonitorAutoscaleSetting#values}
	Values *[]*string `field:"required" json:"values" yaml:"values"`
}

