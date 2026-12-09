// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sentinelalertrulescheduled


type SentinelAlertRuleScheduledEventGrouping struct {
	// The aggregation type of grouping the events.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_alert_rule_scheduled#aggregation_method SentinelAlertRuleScheduled#aggregation_method}
	AggregationMethod *string `field:"required" json:"aggregationMethod" yaml:"aggregationMethod"`
}

