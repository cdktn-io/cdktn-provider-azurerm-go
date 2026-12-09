// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitormetricalert


type MonitorMetricAlertDynamicCriteriaDimension struct {
	// One of the dimension names.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#name MonitorMetricAlert#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The dimension operator.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#operator MonitorMetricAlert#operator}
	Operator *string `field:"required" json:"operator" yaml:"operator"`
	// The list of dimension values.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#values MonitorMetricAlert#values}
	Values *[]*string `field:"required" json:"values" yaml:"values"`
}

