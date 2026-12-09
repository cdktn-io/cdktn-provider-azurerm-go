// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sentinelalertrulescheduled


type SentinelAlertRuleScheduledAlertDetailsOverrideDynamicProperty struct {
	// The name of the dynamic property.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_alert_rule_scheduled#name SentinelAlertRuleScheduled#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The value of the dynamic property.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_alert_rule_scheduled#value SentinelAlertRuleScheduled#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

