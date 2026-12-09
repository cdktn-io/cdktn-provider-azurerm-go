// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitorautoscalesetting


type MonitorAutoscaleSettingProfileRuleMetricTrigger struct {
	// The name of the metric that defines what the rule monitors, such as `Percentage CPU` for `Virtual Machine Scale Sets` and `CpuPercentage` for `App Service Plan`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#metric_name MonitorAutoscaleSetting#metric_name}
	MetricName *string `field:"required" json:"metricName" yaml:"metricName"`
	// The ID of the Resource which the Rule monitors.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#metric_resource_id MonitorAutoscaleSetting#metric_resource_id}
	MetricResourceId *string `field:"required" json:"metricResourceId" yaml:"metricResourceId"`
	// The operator used to compare the metric data and threshold.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#operator MonitorAutoscaleSetting#operator}
	Operator *string `field:"required" json:"operator" yaml:"operator"`
	// How the metrics from multiple instances are combined.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#statistic MonitorAutoscaleSetting#statistic}
	Statistic *string `field:"required" json:"statistic" yaml:"statistic"`
	// The threshold of the metric that triggers the scale action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#threshold MonitorAutoscaleSetting#threshold}
	Threshold *float64 `field:"required" json:"threshold" yaml:"threshold"`
	// How the data that's collected should be combined over time.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#time_aggregation MonitorAutoscaleSetting#time_aggregation}
	TimeAggregation *string `field:"required" json:"timeAggregation" yaml:"timeAggregation"`
	// The granularity of metrics that the rule monitors, which must be one of the pre-defined values returned from the metric definitions for the metric.
	//
	// This value must be between 1 minute and 12 hours and be formatted as an ISO 8601 string.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#time_grain MonitorAutoscaleSetting#time_grain}
	TimeGrain *string `field:"required" json:"timeGrain" yaml:"timeGrain"`
	// The time range for which data is collected, which must be greater than the delay in metric collection (which varies from resource to resource).
	//
	// This value must be between 5 minutes and 12 hours and be formatted as an ISO 8601 string.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#time_window MonitorAutoscaleSetting#time_window}
	TimeWindow *string `field:"required" json:"timeWindow" yaml:"timeWindow"`
	// dimensions block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#dimensions MonitorAutoscaleSetting#dimensions}
	Dimensions interface{} `field:"optional" json:"dimensions" yaml:"dimensions"`
	// Whether to enable metric divide by instance count.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#divide_by_instance_count MonitorAutoscaleSetting#divide_by_instance_count}
	DivideByInstanceCount interface{} `field:"optional" json:"divideByInstanceCount" yaml:"divideByInstanceCount"`
	// The namespace of the metric that defines what the rule monitors, such as `microsoft.compute/virtualmachinescalesets` for `Virtual Machine Scale Sets`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#metric_namespace MonitorAutoscaleSetting#metric_namespace}
	MetricNamespace *string `field:"optional" json:"metricNamespace" yaml:"metricNamespace"`
}

