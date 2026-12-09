// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitormetricalert


type MonitorMetricAlertCriteria struct {
	// The statistic that runs over the metric values.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#aggregation MonitorMetricAlert#aggregation}
	Aggregation *string `field:"required" json:"aggregation" yaml:"aggregation"`
	// One of the metric names to be monitored.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#metric_name MonitorMetricAlert#metric_name}
	MetricName *string `field:"required" json:"metricName" yaml:"metricName"`
	// One of the metric namespaces to be monitored.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#metric_namespace MonitorMetricAlert#metric_namespace}
	MetricNamespace *string `field:"required" json:"metricNamespace" yaml:"metricNamespace"`
	// The criteria operator.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#operator MonitorMetricAlert#operator}
	Operator *string `field:"required" json:"operator" yaml:"operator"`
	// The criteria threshold value that activates the alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#threshold MonitorMetricAlert#threshold}
	Threshold *float64 `field:"required" json:"threshold" yaml:"threshold"`
	// dimension block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#dimension MonitorMetricAlert#dimension}
	Dimension interface{} `field:"optional" json:"dimension" yaml:"dimension"`
	// Whether to skip the metric validation to allow creating an alert rule on a custom metric that isn't yet emitted.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#skip_metric_validation MonitorMetricAlert#skip_metric_validation}
	SkipMetricValidation interface{} `field:"optional" json:"skipMetricValidation" yaml:"skipMetricValidation"`
}

