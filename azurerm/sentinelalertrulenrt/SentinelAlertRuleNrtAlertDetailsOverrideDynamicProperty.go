// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sentinelalertrulenrt


type SentinelAlertRuleNrtAlertDetailsOverrideDynamicProperty struct {
	// The name of the dynamic property.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_alert_rule_nrt#name SentinelAlertRuleNrt#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The value of the dynamic property.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_alert_rule_nrt#value SentinelAlertRuleNrt#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

