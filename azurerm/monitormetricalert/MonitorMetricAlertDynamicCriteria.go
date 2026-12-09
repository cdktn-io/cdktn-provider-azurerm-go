// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitormetricalert


type MonitorMetricAlertDynamicCriteria struct {
	// The statistic that runs over the metric values.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#aggregation MonitorMetricAlert#aggregation}
	Aggregation *string `field:"required" json:"aggregation" yaml:"aggregation"`
	// The extent of deviation required to trigger an alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#alert_sensitivity MonitorMetricAlert#alert_sensitivity}
	AlertSensitivity *string `field:"required" json:"alertSensitivity" yaml:"alertSensitivity"`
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
	// dimension block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#dimension MonitorMetricAlert#dimension}
	Dimension interface{} `field:"optional" json:"dimension" yaml:"dimension"`
	// The number of violations to trigger an alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#evaluation_failure_count MonitorMetricAlert#evaluation_failure_count}
	EvaluationFailureCount *float64 `field:"optional" json:"evaluationFailureCount" yaml:"evaluationFailureCount"`
	// The number of aggregated lookback points.
	//
	// The lookback time window is calculated based on the aggregation granularity (`window_size`) and the selected number of aggregated points.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#evaluation_total_count MonitorMetricAlert#evaluation_total_count}
	EvaluationTotalCount *float64 `field:"optional" json:"evaluationTotalCount" yaml:"evaluationTotalCount"`
	// The [ISO8601](https://en.wikipedia.org/wiki/ISO_8601) date from which to start learning the metric historical data and calculate the dynamic thresholds.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#ignore_data_before MonitorMetricAlert#ignore_data_before}
	IgnoreDataBefore *string `field:"optional" json:"ignoreDataBefore" yaml:"ignoreDataBefore"`
	// Whether to skip the metric validation to allow creating an alert rule on a custom metric that isn't yet emitted.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#skip_metric_validation MonitorMetricAlert#skip_metric_validation}
	SkipMetricValidation interface{} `field:"optional" json:"skipMetricValidation" yaml:"skipMetricValidation"`
}

