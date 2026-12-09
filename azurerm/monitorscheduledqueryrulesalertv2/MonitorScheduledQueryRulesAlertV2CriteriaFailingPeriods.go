// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitorscheduledqueryrulesalertv2


type MonitorScheduledQueryRulesAlertV2CriteriaFailingPeriods struct {
	// The number of violations to trigger an alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_scheduled_query_rules_alert_v2#minimum_failing_periods_to_trigger_alert MonitorScheduledQueryRulesAlertV2#minimum_failing_periods_to_trigger_alert}
	MinimumFailingPeriodsToTriggerAlert *float64 `field:"required" json:"minimumFailingPeriodsToTriggerAlert" yaml:"minimumFailingPeriodsToTriggerAlert"`
	// The number of aggregated look-back points.
	//
	// The look-back time window is calculated based on the aggregation granularity `window_duration` and the selected number of aggregated points.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_scheduled_query_rules_alert_v2#number_of_evaluation_periods MonitorScheduledQueryRulesAlertV2#number_of_evaluation_periods}
	NumberOfEvaluationPeriods *float64 `field:"required" json:"numberOfEvaluationPeriods" yaml:"numberOfEvaluationPeriods"`
}

