// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitorscheduledqueryrulesalertv2


type MonitorScheduledQueryRulesAlertV2Criteria struct {
	// The criteria operator.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_scheduled_query_rules_alert_v2#operator MonitorScheduledQueryRulesAlertV2#operator}
	Operator *string `field:"required" json:"operator" yaml:"operator"`
	// The query to run on logs. The results returned by this query are used to populate the alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_scheduled_query_rules_alert_v2#query MonitorScheduledQueryRulesAlertV2#query}
	Query *string `field:"required" json:"query" yaml:"query"`
	// The criteria threshold value that activates the alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_scheduled_query_rules_alert_v2#threshold MonitorScheduledQueryRulesAlertV2#threshold}
	Threshold *float64 `field:"required" json:"threshold" yaml:"threshold"`
	// The type of aggregation to apply to the data points in aggregation granularity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_scheduled_query_rules_alert_v2#time_aggregation_method MonitorScheduledQueryRulesAlertV2#time_aggregation_method}
	TimeAggregationMethod *string `field:"required" json:"timeAggregationMethod" yaml:"timeAggregationMethod"`
	// dimension block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_scheduled_query_rules_alert_v2#dimension MonitorScheduledQueryRulesAlertV2#dimension}
	Dimension interface{} `field:"optional" json:"dimension" yaml:"dimension"`
	// failing_periods block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_scheduled_query_rules_alert_v2#failing_periods MonitorScheduledQueryRulesAlertV2#failing_periods}
	FailingPeriods *MonitorScheduledQueryRulesAlertV2CriteriaFailingPeriods `field:"optional" json:"failingPeriods" yaml:"failingPeriods"`
	// The column containing the metric measure number.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_scheduled_query_rules_alert_v2#metric_measure_column MonitorScheduledQueryRulesAlertV2#metric_measure_column}
	MetricMeasureColumn *string `field:"optional" json:"metricMeasureColumn" yaml:"metricMeasureColumn"`
	// The column containing the resource ID. The content of the column must be a URI formatted as resource ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_scheduled_query_rules_alert_v2#resource_id_column MonitorScheduledQueryRulesAlertV2#resource_id_column}
	ResourceIdColumn *string `field:"optional" json:"resourceIdColumn" yaml:"resourceIdColumn"`
}

